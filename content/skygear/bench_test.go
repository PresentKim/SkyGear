package skygear

import (
	"github.com/presentkim/skygear/common/itemnet"
	"github.com/presentkim/skygear/content/skygear/netstore"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/conduit"
	"github.com/presentkim/skygear/content/skygear/farm"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/storage"
)

// benchSession returns a session with the area around the origin loaded.
func benchSession(b *testing.B) *session {
	b.Helper()
	s := testSession(b)
	loadAround(s)
	return s
}

// BenchmarkMachineTick ticks a powered crusher that always has input.
func BenchmarkMachineTick(b *testing.B) {
	s := benchSession(b)
	st := placeTestMachine(s, machinePos, machine.KindCrusher)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, ok := st.FirstInput(); !ok {
			_ = st.Insert(item.NewStack(block.Cobblestone{}, 64))
		}
		for _, slot := range st.Def.Output {
			_ = st.Inv().SetItem(slot, item.Stack{})
		}
		s.World.AdvanceTick()
	}
}

// BenchmarkMachineTickStuck ticks a crusher whose output is full.
func BenchmarkMachineTickStuck(b *testing.B) {
	s := benchSession(b)
	st := placeTestMachine(s, machinePos, machine.KindCrusher)
	for i, slot := range st.Def.Output {
		_ = st.Inv().SetItem(slot, item.NewStack(block.Dirt{}, 64).WithValue("fill", i))
	}
	_ = st.Insert(item.NewStack(block.Cobblestone{}, 64))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.World.AdvanceTick()
	}
}

// BenchmarkMarshalSaved flushes the saved state of a session with 2000 crops.
func BenchmarkMarshalSaved(b *testing.B) {
	s := benchSession(b)
	fs := farm.StateOf(s.Session)
	fs.Crops = map[string]*farm.CropRecord{}
	for i := range 2000 {
		fs.Crops[farm.CropKey(cube.Pos{i % 50, 60, i / 50})] = &farm.CropRecord{Kind: "wheat"}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.Flush()
	}
}

// BenchmarkBundleTick ticks the world with 100 conduit bundles placed.
func BenchmarkBundleTick(b *testing.B) {
	s := benchSession(b)
	s.World.Do(func(tx *world.Tx) {
		for i := range 100 {
			tx.SetBlock(machinePos.Add(cube.Pos{i, 0, 0}), conduit.Bundle{Energy: 1, Item: 1}, nil)
		}
	})
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.World.AdvanceTick()
	}
}

// BenchmarkEnergyStep runs the energy step of a network of 50 conduits, a
// generator and 10 machines.
func BenchmarkEnergyStep(b *testing.B) {
	s := benchSession(b)
	gen := placeTestMachine(s, machinePos, machine.KindGenerator)
	gen.Unlimited = false
	s.World.Do(func(tx *world.Tx) {
		for i := range 50 {
			tx.SetBlock(machinePos.Add(cube.Pos{1 + i, 0, 0}), conduit.Bundle{Energy: 1}, nil)
		}
	})
	for i := range 10 {
		m := placeTestMachine(s, machinePos.Add(cube.Pos{1 + i*5, 0, 1}), machine.KindCrusher)
		m.Unlimited = false
	}
	_ = gen.Insert(item.NewStack(item.Coal{}, 64))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.World.Do(func(tx *world.Tx) { s.Fast(tx) })
	}
}

// BenchmarkControllerPeek peeks into a drawer controller with 50 drawers.
func BenchmarkControllerPeek(b *testing.B) {
	s := benchSession(b)
	ctl := machinePos
	placeTestMachine(s, ctl, machine.KindDrawerController)
	s.World.Do(func(tx *world.Tx) {
		n := 0
		for dy := 0; dy < 2 && n < 50; dy++ {
			for dz := 0; dz < 5 && n < 50; dz++ {
				for dx := 1; dx <= 5 && n < 50; dx++ {
					pos := ctl.Add(cube.Pos{dx, dy, dz})
					if pos == ctl {
						continue
					}
					tx.SetBlock(pos, storage.Drawer{Facing: cube.South}, nil)
					n++
				}
			}
		}
		for dx := 1; n < 50; dx++ {
			tx.SetBlock(ctl.Add(cube.Pos{dx, 0, 5}), storage.Drawer{Facing: cube.South}, nil)
			n++
		}
		if got := len(storage.Network(tx, ctl)); got != 50 {
			b.Fatalf("%d drawers in the network, want 50", got)
		}
		storage.ControllerInsert(tx, ctl, item.NewStack(block.Cobblestone{}, 100))
	})
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.World.Do(func(tx *world.Tx) { storage.ControllerPeek(tx, ctl, nil) })
	}
}

// A terminal feeds a line of filtered drawers, their controller, a machine
// and an overflow chest. Include failed probes before the successful route.
func BenchmarkMixedConduits(b *testing.B) {
	b.Run("Idle", func(b *testing.B) { benchMixedConduits(b, 0, false) })
	b.Run("17Kinds", func(b *testing.B) { benchMixedConduits(b, 17, false) })
	b.Run("257Kinds", func(b *testing.B) { benchMixedConduits(b, 257, false) })
	b.Run("257KindsSplit", func(b *testing.B) { benchMixedConduits(b, 257, true) })
}

func benchMixedConduits(b *testing.B, kinds int, split bool) {
	s := benchSession(b)
	ctl := machinePos
	placeTestMachine(s, ctl, machine.KindDrawerController)
	s.World.Do(func(tx *world.Tx) {
		term, ok := netstore.BuildTestNet(tx, ctl.Add(cube.Pos{0, 4, 0}), 0)
		if !ok {
			b.Fatal("test terminal")
		}
		n := itemnet.Network{Tier: 3, Ends: []itemnet.Endpoint{{Pos: term, Mode: itemnet.Input}}}
		output := func(p cube.Pos) {
			n.Ends = append(n.Ends, itemnet.Endpoint{Pos: p, Mode: itemnet.Output, Face: cube.FaceUp})
		}
		for i := range 50 {
			p := ctl.Add(cube.Pos{1 + i%5, i / 25, (i / 5) % 5})
			tx.SetBlock(p, storage.Drawer{Facing: cube.South, Locked: true}, nil)
			output(p)
		}
		output(ctl)
		m := ctl.Add(cube.Pos{0, 0, 6})
		tx.SetBlock(m, machine.New(machine.KindCrusher), nil)
		output(m)
		chest := ctl.Add(cube.Pos{0, 0, 8})
		tx.SetBlock(chest, block.NewChest(), nil)
		output(chest)
		second := chest.Add(cube.Pos{2, 0, 0})
		if split {
			tx.SetBlock(second, block.NewChest(), nil)
			output(second)
		}
		if len(storage.Network(tx, ctl)) != 50 {
			b.Fatal("drawer network")
		}
		source := tx.Block(term).(machine.Machine)
		chestInv := tx.Block(chest).(block.Chest).Inventory(tx, chest)
		for i := 0; i < kinds-1; i++ {
			if source.InsertItems(tx, term, cube.FaceUp, item.NewStack(item.Stick{}, 64).WithValue("variant", int32(i))) != 64 {
				b.Fatal("test disk full")
			}
		}
		want := 0
		if kinds > 0 {
			want = itemnet.RateOf(n.Tier)
			for range 2 {
				source.InsertItems(tx, term, cube.FaceUp, item.NewStack(block.Stone{}, 64))
			}
		}
		b.ResetTimer()
		for range b.N {
			moved := n.Step(tx)
			b.StopTimer()
			if moved != want {
				b.Fatalf("moved %d, want %d", moved, want)
			}
			returned := 0
			crusher := tx.Block(m).(machine.Machine).State
			for _, slot := range crusher.Def.Input {
				if st, _ := crusher.Inv().Item(slot); !st.Empty() {
					returned += source.InsertItems(tx, term, cube.FaceUp, st)
					_ = crusher.Inv().SetItem(slot, item.Stack{})
				}
			}
			for _, st := range chestInv.Slots() {
				if !st.Empty() {
					returned += source.InsertItems(tx, term, cube.FaceUp, st)
				}
			}
			if split {
				other := tx.Block(second).(block.Chest).Inventory(tx, second)
				count := 0
				for _, st := range other.Slots() {
					if !st.Empty() {
						count += source.InsertItems(tx, term, cube.FaceUp, st)
					}
				}
				if count != want/2 {
					b.Fatalf("uneven distribution: %d", count)
				}
				returned += count
				other.Clear()
			}
			if returned != want {
				b.Fatalf("returned %d, want %d", returned, want)
			}
			chestInv.Clear()
			b.StartTimer()
		}
	})
}

func BenchmarkFactoryScale(b *testing.B) {
	for _, kind := range []string{machine.KindFeller, machine.KindCrusher, machine.KindSolarGenerator, machine.KindVacuum, machine.KindAlloy, machine.KindHarvester, machine.KindCrafter, machine.KindAutoSieve, machine.KindFurnace, machine.KindHydroGenerator, machine.KindMiner, machine.KindLab, machine.KindCollector} {
		b.Run(kind, func(b *testing.B) {
			s := benchSession(b)
			s.World.Do(func(tx *world.Tx) {
				var machines [256]machine.Machine
				var positions [256]cube.Pos
				for i := range machines {
					m := machine.New(kind)
					m.State.Unlimited = true
					if kind == machine.KindCrafter {
						m.State.SetRecipe(&machinerecipe.Crafter{ID: "bench", Out: item.NewStack(block.Stone{}, 1), Reqs: []machinerecipe.CrafterReq{{Need: item.NewStack(block.Cobblestone{}, 1), Count: 1}}})
						_ = m.State.Inv().SetItem(m.State.Def.Input[0], item.NewStack(block.Cobblestone{}, 64))
					}
					pos := machinePos.Add(cube.Pos{i % 16, 0, i / 16})
					tx.SetBlock(pos, m, nil)
					machines[i], positions[i] = m, pos
				}
				tick := int64(0)
				for b.Loop() {
					tick++
					for i, m := range machines {
						if kind == machine.KindFeller || kind == machine.KindVacuum || kind == machine.KindHarvester {
							m.State.Progress = m.State.Def.Interval
						}
						tx.Block(positions[i]).(machine.Machine).Tick(tick, positions[i], tx)
					}
				}
			})
		})
	}
}
