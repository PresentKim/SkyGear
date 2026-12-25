package conduit_test

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/presentkim/skygear/common/energy"
	"github.com/presentkim/skygear/common/fluidnet"
	"github.com/presentkim/skygear/common/itemnet"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/conduit"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machine/machinetest"
)

// run advances n steps of four ticks, calling Fast (which moves the energy)
// after each, as the instance does.
func runSteps(s core.Lifecycle, n int) {
	for range n {
		coretest.Tick(s, 4)
		s.World.Do(func(tx *world.Tx) { s.Fast(tx) })
	}
}

// TestGeneratorBurnsFuelIntoEnergy: a coal burns for its 80 seconds at 20
// RE/t; a full buffer stops the burning.
func TestGeneratorBurnsFuelIntoEnergy(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	st := machinetest.Place(s, machinetest.Pos, machine.KindGenerator)
	st.Unlimited = false
	if !st.Insert(item.NewStack(item.Coal{}, 2)) {
		t.Fatal("coal was not taken as fuel")
	}
	if st.Insert(item.NewStack(block.Stone{}, 1)) {
		t.Fatal("stone was taken as fuel")
	}
	coretest.Tick(s, 10)
	if st.Energy != 10*machine.GeneratorOutput {
		t.Fatalf("%d RE after 10 ticks, want %d", st.Energy, 10*machine.GeneratorOutput)
	}
	if st.Burn != 1600-10 {
		t.Errorf("burn %d, want %d", st.Burn, 1600-10)
	}
	// With a full buffer nothing burns.
	st.Energy = st.Def.EnergyCap
	burn := st.Burn
	coretest.Tick(s, 10)
	if st.Energy != st.Def.EnergyCap || st.Burn != burn {
		t.Errorf("a full generator burned: energy %d burn %d", st.Energy, st.Burn)
	}
	// The generator gives it away and burns on.
	if got := (machine.Machine{Kind: machine.KindGenerator, State: st}).ExtractEnergy(nil, machinetest.Pos, cube.FaceEast, 500, false); got != 500 {
		t.Errorf("extracted %d", got)
	}
	coretest.Tick(s, 5)
	if st.Burn >= burn {
		t.Error("the generator did not burn on after room came")
	}
}

func TestGeneratorOutOfFuelPushesStoredEnergy(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	gen := machinetest.Place(s, machinetest.Pos, machine.KindGenerator)
	gen.Unlimited = false
	gen.Energy = 9605
	sink := machinetest.Place(s, machinetest.Pos.Add(cube.Pos{1, 0, 0}), machine.KindCrusher)
	sink.Unlimited = false
	runSteps(s, 20)
	if sink.Energy == 0 || gen.Energy >= 9605 {
		t.Fatalf("generator %d RE, neighbour %d RE", gen.Energy, sink.Energy)
	}
}

// TestPowerLine: a generator, two conduits and a crusher: the crusher gets
// energy and works; without the generator it stalls.
func TestPowerLine(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	gen := machinetest.Place(s, machinetest.Pos, machine.KindGenerator)
	gen.Unlimited = false
	crusher := machinetest.Place(s, machinetest.Pos.Add(cube.Pos{3, 0, 0}), machine.KindCrusher)
	crusher.Unlimited = false
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(machinetest.Pos.Add(cube.Pos{1, 0, 0}), conduit.Bundle{Energy: 1}, nil)
		tx.SetBlock(machinetest.Pos.Add(cube.Pos{2, 0, 0}), conduit.Bundle{Energy: 1}, nil)
	})
	_ = crusher.Insert(item.NewStack(block.Cobblestone{}, 3))
	runSteps(s, 30)
	if machine.OutputCount(crusher, block.Gravel{}) != 0 || crusher.Energy != 0 {
		t.Fatalf("the crusher worked without a generator: %d gravel, %d RE", machine.OutputCount(crusher, block.Gravel{}), crusher.Energy)
	}
	if !crusher.Stalled {
		t.Error("a crusher without energy does not say it is stalled")
	}
	_ = gen.Insert(item.NewStack(item.Coal{}, 1))
	runSteps(s, 120)
	if crusher.Energy == 0 && machine.OutputCount(crusher, block.Gravel{}) == 0 {
		t.Fatal("no energy reached the crusher")
	}
	if machine.OutputCount(crusher, block.Gravel{}) == 0 {
		t.Errorf("the powered crusher made no gravel (energy %d, progress %d)", crusher.Energy, crusher.Progress)
	}
	// The conduits showed their arms.
	s.World.Do(func(tx *world.Tx) {
		c := tx.Block(machinetest.Pos.Add(cube.Pos{1, 0, 0})).(conduit.Bundle)
		want := 1<<4 | 1<<5 // west (the generator) and east (the next conduit)
		if c.EConn != want || c.IConn != 0 {
			t.Errorf("conduit connections %b %b, want %b", c.EConn, c.IConn, want)
		}
	})
}

// TestConduitsOnlyJoinEnergyBlocks: a conduit next to a sieve (no energy
// role) or a crusher (a sink) connects only to the crusher; a conduit item
// (no state) does not.
func TestConduitsOnlyJoinEnergyBlocks(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	machinetest.Place(s, machinetest.Pos.Add(cube.Pos{1, 0, 0}), machine.KindCrusher)
	machinetest.Place(s, machinetest.Pos.Add(cube.Pos{-1, 0, 0}), machine.KindSieve)
	s.World.Do(func(tx *world.Tx) {
		if conduit.JoinsEnergy(tx.Block(machinetest.Pos.Add(cube.Pos{-1, 0, 0}))) {
			t.Error("a conduit joins a hand sieve")
		}
		if !conduit.JoinsEnergy(tx.Block(machinetest.Pos.Add(cube.Pos{1, 0, 0}))) {
			t.Error("a conduit does not join a crusher")
		}
		if conduit.JoinsEnergy(block.Stone{}) {
			t.Error("a conduit joins stone")
		}
		if src, snk := energy.RolesOf(machine.Machine{Kind: machine.KindCrusher}); src != nil || snk != nil {
			t.Error("a machine item has energy ports")
		}
	})
}

// TestItemConduitMovesItems: a chest gives over a conduit into another chest
// (tier 1: 32 items a second), and the modes survive the arms being
// refreshed.
func TestItemConduitMovesItems(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	from, mid, to := machinetest.Pos, machinetest.Pos.Add(cube.Pos{1, 0, 0}), machinetest.Pos.Add(cube.Pos{2, 0, 0})
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(from, block.NewChest(), nil)
		tx.SetBlock(to, block.NewChest(), nil)
		_, _ = tx.Block(from).(block.Chest).Inventory(tx, from).AddItem(item.NewStack(block.Stone{}, 64))
		c := conduit.Bundle{Item: 1}
		c.Modes[cube.FaceWest] = itemnet.Input
		c.Modes[cube.FaceEast] = itemnet.Output
		tx.SetBlock(mid, c, nil)
	})
	runSteps(s, 5)
	s.World.Do(func(tx *world.Tx) {
		got := 0
		for _, st := range tx.Block(to).(block.Chest).Inventory(tx, to).Slots() {
			got += st.Count()
		}
		if got != itemnet.RateOf(1) {
			t.Errorf("%d stone moved in one second, want %d", got, itemnet.RateOf(1))
		}
		c := tx.Block(mid).(conduit.Bundle)
		if c.Modes[cube.FaceWest] != itemnet.Input || c.Modes[cube.FaceEast] != itemnet.Output {
			t.Errorf("modes after refreshing: %v", c.Modes)
		}
		if c.IConn != 1<<4|1<<5 || c.EConn != 0 {
			t.Errorf("connections %b %b", c.EConn, c.IConn)
		}
	})
}

// TestConduitsShareABundle: placing an energy and then an item conduit on the
// same block puts both in one bundle; a second conduit of a kind needs a block
// of its own; breaking the bundle gives both back; and the two kinds of
// conduit keep to their own networks.
func TestConduitsShareABundle(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		use := func(it world.Item, at cube.Pos, face cube.Face) bool {
			_ = p.Inventory().SetItem(0, item.NewStack(it, 4))
			p.SetHeldItems(item.NewStack(it, 4), item.Stack{})
			ctx := &item.UseContext{}
			return it.(item.UsableOnBlock).UseOnBlock(at, face, mgl64.Vec3{}, tx, p, ctx)
		}
		if !use(conduit.EnergyConduit{Tier: 2}, pos.Side(cube.FaceWest), cube.FaceEast) {
			t.Fatal("the energy conduit was not placed")
		}
		b, ok := tx.Block(pos).(conduit.Bundle)
		if !ok || b.Energy != 2 || b.Item != 0 {
			t.Fatalf("placed %#v", tx.Block(pos))
		}
		if !use(conduit.ItemConduit{Tier: 3}, pos, cube.FaceUp) {
			t.Fatal("the item conduit was not put into the bundle")
		}
		b = tx.Block(pos).(conduit.Bundle)
		if b.Energy != 2 || b.Item != 3 || tx.Block(pos.Side(cube.FaceUp)) != (block.Air{}) {
			t.Fatalf("bundle %#v, above %#v", b, tx.Block(pos.Side(cube.FaceUp)))
		}
		if use(conduit.EnergyConduit{Tier: 1}, pos, cube.FaceUp) {
			t.Error("a second energy conduit went into a full bundle")
		}
		if _, ok := energy.IsConduit(b); !ok {
			t.Error("the bundle is no energy conduit")
		}
		if _, ok := itemnet.IsConduit(b); !ok {
			t.Error("the bundle is no item conduit")
		}
		if _, ok := energy.IsConduit(conduit.Bundle{Item: 1}); ok {
			t.Error("a bundle with only an item conduit carries energy")
		}
		if _, ok := itemnet.IsConduit(conduit.Bundle{Energy: 1}); ok {
			t.Error("a bundle with only an energy conduit carries items")
		}
		if drops := b.BreakInfo().Drops(item.Tool(nil), nil); len(drops) != 2 {
			t.Errorf("drops %v", drops)
		}
	})
}

// TestConduitStateFollowsTheBundle: a placed conduit's block state carries its
// look; putting another conduit into the bundle or connecting it changes it.
func TestConduitStateFollowsTheBundle(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	look := func(tx *world.Tx) (int, bool) {
		b, ok := tx.Block(pos).(conduit.Bundle)
		if !ok {
			return 0, false
		}
		_, props := b.EncodeBlock()
		return int(props["skygear:shape"].(int32)), true
	}
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		use := func(it world.Item, at cube.Pos, face cube.Face) {
			p.SetHeldItems(item.NewStack(it, 4), item.Stack{})
			ctx := &item.UseContext{}
			it.(item.UsableOnBlock).UseOnBlock(at, face, mgl64.Vec3{}, tx, p, ctx)
		}
		use(conduit.EnergyConduit{Tier: 2}, pos.Side(cube.FaceWest), cube.FaceEast)
		if v, ok := look(tx); !ok || v != conduit.Code(2, 0)*conduit.Codes {
			t.Fatalf("look %d (%v) after placing an energy conduit, want %d", v, ok, conduit.Code(2, 0)*conduit.Codes)
		}
		use(conduit.ItemConduit{Tier: 1}, pos, cube.FaceUp)
		if v, ok := look(tx); !ok || v != conduit.Code(2, 0)*conduit.Codes+conduit.Code(1, 0) {
			t.Fatalf("look %d (%v) after adding an item conduit", v, ok)
		}
		// A chest beside it: the item conduit reaches for it, the energy one does not.
		tx.SetBlock(pos.Side(cube.FaceEast), block.NewChest(), nil)
		b := tx.Block(pos).(conduit.Bundle)
		b.Refresh(pos, tx)
		b = tx.Block(pos).(conduit.Bundle)
		if b.Modes[cube.FaceEast] != itemnet.Off || b.IConn != 0 {
			t.Fatalf("a new item conduit reaches the chest: mode %v, connections %b", b.Modes[cube.FaceEast], b.IConn)
		}
		b.Modes[cube.FaceEast] = itemnet.Both
		tx.SetBlock(pos, b, nil)
		b.Refresh(pos, tx)
		b = tx.Block(pos).(conduit.Bundle)
		if b.EConn != 0 || b.IConn != 1<<5 {
			t.Fatalf("connections energy %b item %b, want only the item conduit towards the chest", b.EConn, b.IConn)
		}
		if v, _ := look(tx); v != conduit.Code(2, 0)*conduit.Codes+conduit.Code(1, 1<<5) {
			t.Errorf("look %d after the chest came", v)
		}
	})
}

// TestConduitPlacementWays: a conduit goes into the bundle that was clicked if
// it has room; otherwise it does nothing, but while sneaking the bundle counts
// as the ground and the conduit goes into a bundle (or a new one) on the
// clicked side; a block behind a thin conduit that was clicked puts the
// conduit into the bundle in front of it if it has room.
func TestConduitPlacementWays(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		use := func(it world.Item, at cube.Pos, face cube.Face) bool {
			p.SetHeldItems(item.NewStack(it, 8), item.Stack{})
			return it.(item.UsableOnBlock).UseOnBlock(at, face, mgl64.Vec3{}, tx, p, &item.UseContext{})
		}
		tx.SetBlock(pos, conduit.Bundle{Energy: 1}, nil)
		// the same kind on the bundle does nothing
		if use(conduit.EnergyConduit{Tier: 1}, pos, cube.FaceUp) {
			t.Fatal("an energy conduit went into a bundle that has one")
		}
		if _, ok := tx.Block(pos.Side(cube.FaceUp)).(conduit.Bundle); ok {
			t.Fatal("a conduit was placed above while standing")
		}
		// sneaking: the bundle is the ground
		p.StartSneaking()
		if !use(conduit.EnergyConduit{Tier: 1}, pos, cube.FaceUp) {
			t.Fatal("a sneaking player could not place on a bundle")
		}
		if b, ok := tx.Block(pos.Side(cube.FaceUp)).(conduit.Bundle); !ok || b.Energy != 1 {
			t.Fatalf("above the bundle: %#v", tx.Block(pos.Side(cube.FaceUp)))
		}
		// sneaking with a kind the bundle lacks still places beside it
		if !use(conduit.ItemConduit{Tier: 1}, pos, cube.FaceNorth) {
			t.Fatal("could not place beside while sneaking")
		}
		if b, ok := tx.Block(pos.Side(cube.FaceNorth)).(conduit.Bundle); !ok || b.Item != 1 || b.Energy != 0 {
			t.Fatalf("beside the bundle: %#v", tx.Block(pos.Side(cube.FaceNorth)))
		}
		p.StopSneaking()
		// a block behind a thin conduit: a stone east of the bundle, clicked
		// on its west face, puts the conduit into the bundle in front of it
		stone := pos.Side(cube.FaceEast)
		tx.SetBlock(stone, block.Stone{}, nil)
		if !use(conduit.FluidConduit{Tier: 1}, stone, cube.FaceWest) {
			t.Fatal("clicking the block behind a conduit placed nothing")
		}
		if b := tx.Block(pos).(conduit.Bundle); b.Fluid != 1 || b.Energy != 1 {
			t.Fatalf("the bundle in front of the block: %#v", b)
		}
		// and with no room there nothing is placed
		if use(conduit.FluidConduit{Tier: 1}, stone, cube.FaceWest) {
			t.Error("a second fluid conduit went into the bundle")
		}
	})
}

// TestConduitPlates: an item conduit beside a chest gets a connector plate on
// that side only (not on the sides with nothing), its look carries the side, the
// kind and the mode and channels; the plate's square on the block it touches is
// where a click counts; and the plates go with the bundle.
func TestConduitPlates(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(machinetest.Pos, block.NewChest(), nil)
		b := conduit.Bundle{Item: 1, Energy: 1}
		b.Modes[cube.FaceWest] = itemnet.Input
		b.Extract[cube.FaceWest], b.Insert[cube.FaceWest] = 5, 9
		tx.SetBlock(pos, b, nil)
		b.Refresh(pos, tx)
		west := conduit.PlateKey{Pos: pos, Side: 4}
		h, ok := conduit.LocalOf(s.Session).Plates[west]
		if !ok || len(conduit.LocalOf(s.Session).Plates) != 1 {
			t.Fatalf("plates %v, want one on the west side", conduit.LocalOf(s.Session).Plates)
		}
		e, alive := h.Entity(tx)
		if !alive {
			t.Fatal("the plate entity is gone")
		}
		plate := e.(*conduit.Plate)
		want := int32(4 + 6*2 + 48*int(itemnet.Input) + 192*5 + 3072*9)
		if plate.Variant() != want || plate.MarkVariant() != 1+4*1 {
			t.Errorf("look %d %d, want %d %d", plate.Variant(), plate.MarkVariant(), want, 5)
		}
		if plate.Position().X() != float64(pos[0])+0.5 {
			t.Errorf("the plate stands at %v", plate.Position())
		}
		// a click on the chest's east face in the middle is on the plate, one near the edge is not
		if _, _, side, ok := conduit.PlateHit(tx, machinetest.Pos, cube.FaceEast, mgl64.Vec3{1, 0.5, 0.55}); !ok || side != 4 {
			t.Errorf("a click in the middle missed the plate (side %d, %v)", side, ok)
		}
		if _, _, _, ok := conduit.PlateHit(tx, machinetest.Pos, cube.FaceEast, mgl64.Vec3{1, 0.5, 0.95}); ok {
			t.Error("a click near the edge hit the plate")
		}
		if _, _, _, ok := conduit.PlateHit(tx, machinetest.Pos, cube.FaceNorth, mgl64.Vec3{0.5, 0.5, 0}); ok {
			t.Error("a click on a face with no conduit hit a plate")
		}
		// the settings survive the NBT
		back := conduit.Bundle{}.DecodeNBT(b.EncodeNBT()).(conduit.Bundle)
		if back.Extract[cube.FaceWest] != 5 || back.Insert[cube.FaceWest] != 9 || back.Modes[cube.FaceWest] != itemnet.Input {
			t.Errorf("after NBT: %v %v %v", back.Extract, back.Insert, back.Modes)
		}
		// switching the side off takes its plate entity away, since the pack
		// draws nothing there, but a click on its square still finds the side
		// so it can be switched on again
		b.Modes[cube.FaceWest] = itemnet.Off
		tx.SetBlock(pos, b, nil)
		b.Refresh(pos, tx)
		if _, ok := conduit.LocalOf(s.Session).Plates[west]; ok {
			t.Error("an off side kept a plate entity that draws nothing")
		}
		if _, _, side, ok := conduit.PlateHit(tx, machinetest.Pos, cube.FaceEast, mgl64.Vec3{1, 0.5, 0.55}); !ok || side != 4 {
			t.Errorf("a click on an off side missed it (side %d, %v)", side, ok)
		}
		if st := conduit.PlateStatsOf(s.Session, tx); st.Live != 0 || st.Hidden != 1 || st.Spawned != 1 || st.Removed != 1 {
			t.Errorf("stats after switching off: %+v", st)
		}
		// and on again: the plate comes back
		b.Modes[cube.FaceWest] = itemnet.Both
		tx.SetBlock(pos, b, nil)
		b.Refresh(pos, tx)
		if _, ok := conduit.LocalOf(s.Session).Plates[west]; !ok {
			t.Error("a side switched on again has no plate")
		}
		conduit.RemoveVisual(s.Session, tx, pos)
		if len(conduit.LocalOf(s.Session).Plates) != 0 {
			t.Errorf("plates left after the bundle went: %v", conduit.LocalOf(s.Session).Plates)
		}
		if st := conduit.PlateStatsOf(s.Session, tx); st.Live != 0 || st.Hidden != 0 {
			t.Errorf("stats after the bundle went: %+v", st)
		}
	})
}

// TestEnergyOnlySideHasNoPlate: an energy conduit beside a machine has a
// connector there but no plate entity, since the pack draws only the item
// conduit's collar and arrows; a click on the machine's face still finds the
// side.
func TestEnergyOnlySideHasNoPlate(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	machinetest.Place(s, machinetest.Pos, machine.KindCrusher)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	s.World.Do(func(tx *world.Tx) {
		b := conduit.Bundle{Energy: 1}
		tx.SetBlock(pos, b, nil)
		b.Refresh(pos, tx)
		b = tx.Block(pos).(conduit.Bundle)
		if b.EConn == 0 {
			t.Fatalf("the energy conduit did not connect to the machine: %#v", b)
		}
		if n := len(conduit.LocalOf(s.Session).Plates); n != 0 {
			t.Errorf("%d plate entities on an energy-only bundle", n)
		}
		if st := conduit.PlateStatsOf(s.Session, tx); st.Hidden != 1 {
			t.Errorf("stats: %+v, want one hidden side", st)
		}
		if _, _, side, ok := conduit.PlateHit(tx, machinetest.Pos, cube.FaceEast, mgl64.Vec3{1, 0.5, 0.5}); !ok || side != 4 {
			t.Errorf("a click on the energy side missed it (side %d, %v)", side, ok)
		}
	})
}

// TestExtractAndInsertFlags: the settings form's two switches make the modes.
func TestExtractAndInsertFlags(t *testing.T) {
	for _, c := range []struct {
		extract, insert bool
		want            itemnet.Mode
	}{{true, true, itemnet.Both}, {true, false, itemnet.Input}, {false, true, itemnet.Output}, {false, false, itemnet.Off}} {
		m := itemnet.ModeOf(c.extract, c.insert)
		if m != c.want || m.Gives() != c.extract || m.Takes() != c.insert {
			t.Errorf("ModeOf(%v, %v) = %v", c.extract, c.insert, m)
		}
	}
}

// TestPlateFormsOpen: the settings form and the channel picker open for a side
// with a plate (and nothing happens for a side without).
func TestPlateFormsOpen(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		tx.SetBlock(machinetest.Pos, block.NewChest(), nil)
		tx.SetBlock(pos, conduit.Bundle{Item: 1, Energy: 1}, nil)
		b := tx.Block(pos).(conduit.Bundle)
		b.Refresh(pos, tx)
		conduit.ShowPlateForm(s.Session, p, tx, pos, 4)
		conduit.ShowSides(s.Session, p, tx, pos, 4)
		board := conduit.SideBoard(s.Session, p, tx, pos, 4)
		west := board.Sides[cube.FaceWest].Ports
		if len(west) != 2 || len(west[1].Choices) != itemnet.Channels+1 || west[1].Choices[0].Colour != "" || west[1].Choices[1].Colour == "" {
			t.Fatalf("west side ports %v", west)
		}
		west[1].Choices[2].Run(p, tx)
		if got := tx.Block(pos).(conduit.Bundle); !got.Modes[cube.FaceWest].Gives() || got.Extract[cube.FaceWest] != 1 {
			t.Errorf("chose extract channel: %v %v", got.Modes, got.Extract)
		}
		conduit.ShowPlateForm(s.Session, p, tx, pos, 0) // no plate below
		conduit.SetPlateState(s.Session, tx, pos, cube.FaceWest, true, 2)
		if got := tx.Block(pos).(conduit.Bundle); !got.Modes[cube.FaceWest].Gives() || got.Extract[cube.FaceWest] != 1 {
			t.Errorf("set extract channel: %v %v", got.Modes, got.Extract)
		}
		// the form's changes are stored as modes and channels
		b = tx.Block(pos).(conduit.Bundle)
		b.Modes[cube.FaceWest] = itemnet.ModeOf(false, true)
		b.Insert[cube.FaceWest] = 3
		conduit.StoreSide(s.Session, tx, pos, b)
		got := tx.Block(pos).(conduit.Bundle)
		if got.Modes[cube.FaceWest] != itemnet.Output || got.Insert[cube.FaceWest] != 3 {
			t.Errorf("stored %v %v", got.Modes, got.Insert)
		}
	})
}

// TestConduitBlockSizes: the conduit block collides, is pointed at and is
// shaped like the 12 pixels its conduits take (the energy, item and fluid
// lanes in 9, the network lane in the low corner), not a full block, sent
// to the client with x mirrored; fluid conduits move EnderIO's 200, 1000 and
// 8000 mB a tick.
func TestConduitBlockSizes(t *testing.T) {
	for name, props := range map[string]customblock.Properties{"bundle": conduit.Bundle{}.Properties()} {
		if props.CollisionBox != conduit.BundleClientBox || props.SelectionBox != conduit.BundleClientBox {
			t.Errorf("%s: collision %v, selection %v, want %v", name, props.CollisionBox, props.SelectionBox, conduit.BundleClientBox)
		}
	}
	box, client := conduit.BundleSelection, conduit.BundleClientBox
	for axis := range 3 {
		if w := (box.Max()[axis] - box.Min()[axis]) * 16; w < 11.99 || w > 12.01 {
			t.Errorf("axis %d: the box is %v pixels wide", axis, w)
		}
	}
	if lo, hi := 1-client.Max()[0], 1-client.Min()[0]; lo-box.Min()[0] > 1e-9 || box.Min()[0]-lo > 1e-9 || hi-box.Max()[0] > 1e-9 || box.Max()[0]-hi > 1e-9 {
		t.Errorf("client box %v is not the box %v mirrored in x", client, box)
	}
	for tier, want := range map[int]int{1: 200, 2: 1000, 3: 8000} {
		if fluidnet.RateOf(tier) != want {
			t.Errorf("fluid tier %d moves %d mB/t, want %d", tier, fluidnet.RateOf(tier), want)
		}
	}
}

// TestPlateClicksWithAnythingInHand: a click on the plate's square on the block
// it touches, or on the conduit, opens the settings whatever is in hand, unless
// the held conduit goes into that conduit; sneaking places instead.
func TestPlateClicksWithAnythingInHand(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		tx.SetBlock(machinetest.Pos, block.NewChest(), nil)
		tx.SetBlock(pos, conduit.Bundle{Item: 1}, nil)
		b := tx.Block(pos).(conduit.Bundle)
		b.Refresh(pos, tx)
		click := func(at cube.Pos, face cube.Face, held item.Stack, sneak bool) bool {
			p.SetHeldItems(held, item.Stack{})
			if sneak {
				p.StartSneaking()
			} else {
				p.StopSneaking()
			}
			ctx := player.NewEventContext(tx, p)
			s.Handler(p).HandleItemUseOnBlock(ctx, at, face, mgl64.Vec3{1, 0.5, 0.5})
			if ctx.Cancelled() {
				return true
			}
			act, ok := tx.Block(at).(block.Activatable)
			return ok && (!sneak || held.Empty()) && act.Activate(at, face, tx, p, &item.UseContext{})
		}
		pick := item.NewStack(item.Pickaxe{Tier: item.ToolTierIron}, 1)
		stone := item.NewStack(block.Stone{}, 1)
		if !click(machinetest.Pos, cube.FaceEast, pick, false) {
			t.Error("a pickaxe in hand: the chest face with the plate did not open the settings")
		}
		if !click(machinetest.Pos, cube.FaceEast, item.Stack{}, false) {
			t.Error("an empty hand: the chest face did not open the settings")
		}
		if !click(pos, cube.FaceUp, stone, false) {
			t.Error("a block in hand: the conduit did not open the settings")
		}
		if !click(pos, cube.FaceUp, item.NewStack(conduit.ItemConduit{Tier: 1}, 1), false) {
			t.Error("an item conduit in hand: the conduit that has one did not open the settings")
		}
		if click(pos, cube.FaceUp, item.NewStack(conduit.EnergyConduit{Tier: 1}, 1), false) {
			t.Error("an energy conduit in hand did not go into the conduit")
		}
		if click(pos, cube.FaceUp, stone, true) || click(machinetest.Pos, cube.FaceEast, pick, true) {
			t.Error("sneaking: the click was taken")
		}
	})
}

// TestChannelItems: a side state shows a barrier when off and concrete in the
// channel's colour when on; every state has an icon and every channel its own
// colour square.
func TestChannelItems(t *testing.T) {
	if _, ok := conduit.ChannelItem(0).(block.Barrier); !ok {
		t.Errorf("off shows %T", conduit.ChannelItem(0))
	}
	colours := map[string]bool{}
	for c := range itemnet.Channels {
		got, ok := conduit.ChannelItem(1 + c).(block.Concrete)
		if !ok || got.Colour != conduit.ChannelColours[c] {
			t.Errorf("channel %d shows %v", c, conduit.ChannelItem(1+c))
		}
		if ui.ItemIcon(conduit.ChannelItem(1+c)) == "" {
			t.Errorf("channel %d has no icon", c)
		}
		colours[conduit.ChannelColour(c)] = true
	}
	if len(colours) != itemnet.Channels {
		t.Errorf("%d colour squares for %d channels", len(colours), itemnet.Channels)
	}
}

// TestNextPlateSide: clicking a conduit where no plate sits opens the plates in
// turn, one per click, and starts over after the last.
func TestNextPlateSide(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	pos := machinetest.Pos.Add(cube.Pos{1, 0, 0})
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		tx.SetBlock(pos.Side(cube.FaceWest), block.NewChest(), nil)
		tx.SetBlock(pos.Side(cube.FaceEast), block.NewChest(), nil)
		tx.SetBlock(pos, conduit.Bundle{Item: 1}, nil)
		b := tx.Block(pos).(conduit.Bundle)
		b.Refresh(pos, tx)
		b = tx.Block(pos).(conduit.Bundle)
		var got []int
		for range 3 {
			side, ok := conduit.NextPlateSide(s.Session, p, tx, pos, b)
			if !ok {
				t.Fatal("no plate side")
			}
			got = append(got, side)
		}
		west, east := conduit.FaceIndex(cube.FaceWest), conduit.FaceIndex(cube.FaceEast)
		first, second := min(west, east), max(west, east)
		if got[0] != first || got[1] != second || got[2] != first {
			t.Errorf("sides %v, want %d %d %d", got, first, second, first)
		}
		tx.SetBlock(pos, conduit.Bundle{Item: 1}, nil)
		tx.SetBlock(pos.Side(cube.FaceWest), block.Air{}, nil)
		tx.SetBlock(pos.Side(cube.FaceEast), block.Air{}, nil)
		if _, ok := conduit.NextPlateSide(s.Session, p, tx, pos, conduit.Bundle{Item: 1}); ok {
			t.Error("a side without targets was found")
		}
	})
}

// TestChestOpensUnderConduit: a chest with a conduit bundle above it opens (the
// block above must diffuse little light).
func TestChestOpensUnderConduit(t *testing.T) {
	var _ block.LightDiffuser = conduit.Bundle{}
	if (conduit.Bundle{}).LightDiffusionLevel() > 2 {
		t.Error("a bundle blocks light")
	}
}
