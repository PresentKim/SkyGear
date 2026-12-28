package storage

import (
	"log/slog"
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player/debug"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/platform/instance"
)

func init() { world.DefaultBlockRegistry.Finalize() }

func perfSession(t testing.TB) *core.Session {
	t.Helper()
	w := world.Config{Synchronous: true, Entities: entity.DefaultRegistry.Config().New(append(entity.DefaultRegistry.Types(), HolderType))}.New()
	t.Cleanup(func() { _ = w.Close() })
	s := core.New(core.Config{World: w, Clock: instance.NewClock(0, 1, 0, 20*time.Minute), SaveID: 1, SaveName: "t", HostID: "h", Log: slog.Default()})
	core.Register(s)
	t.Cleanup(func() { core.Unregister(s); s.Close() })
	return s
}

func TestControllerSeesNewDrawer(t *testing.T) {
	s := perfSession(t)
	tick := int64(1)
	old := networkTick
	networkTick = func() int64 { return tick }
	t.Cleanup(func() { networkTick = old })
	ctl := cube.Pos{0, 64, 0}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(ctl, machine.New(machine.KindDrawerController), nil)
		tx.SetBlock(ctl.Side(cube.FaceEast), Drawer{Facing: cube.South}, nil)
		if n := len(Network(tx, ctl)); n != 1 {
			t.Fatalf("%d drawers, want 1", n)
		}
		tx.SetBlock(ctl.Side(cube.FaceWest), Drawer{Facing: cube.South}, nil)
		tick++
		if n := len(Network(tx, ctl)); n != 2 {
			t.Fatalf("next tick: %d drawers, want 2", n)
		}
		// Cached within the tick, but values are always fresh.
		ControllerInsert(tx, ctl, item.NewStack(block.Cobblestone{}, 10))
		if got := ControllerPeek(tx, ctl, nil); got.Count() != 10 {
			t.Fatalf("peek count %d, want 10", got.Count())
		}
		tx.SetBlock(ctl.Side(cube.FaceEast), block.Air{}, nil)
		if n := len(Network(tx, ctl)); n != 1 {
			t.Fatalf("broken drawer still found: %d", n)
		}
	})
}

func TestLabelBatched(t *testing.T) {
	s := perfSession(t)
	pos := cube.Pos{0, 64, 0}
	s.World.Do(func(tx *world.Tx) {
		d := Drawer{Facing: cube.South}
		tx.SetBlock(pos, d, nil)
		refreshDisplay(s, tx, pos, d)
		d.Item, d.Count = item.NewStack(block.Cobblestone{}, 1), 0
		sent := 0
		var last debug.Shape
		count := func() {
			if sh, ok := s.Shape(DrawerLabelKey(pos)); ok && sh != last {
				last = sh
				sent++
			}
		}
		tick := int64(100)
		d.Tick(tick, pos, tx)
		for i := 1; i <= 10; i++ {
			tick++
			d.Count = int64(i)
			SetDrawer(s, tx, pos, d)
			d.Tick(tick, pos, tx)
			count()
		}
		if sent > 1 {
			t.Fatalf("%d label updates in 10 ticks, want <= 1", sent)
		}
		for i := 0; i < 20; i++ {
			tick++
			d.Tick(tick, pos, tx)
			count()
		}
		got, _ := s.Shape(DrawerLabelKey(pos))
		if txt := got.(*debug.Text).Text; txt != d.label() {
			t.Fatalf("final label %q, want %q", txt, d.label())
		}
		if sent > 2 {
			t.Fatalf("%d label updates, want <= 2", sent)
		}
	})
}

func BenchmarkLargeDrawer(b *testing.B) {
	s := perfSession(b)
	ctl := cube.Pos{0, 64, 0}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(ctl, machine.New(machine.KindDrawerController), nil)
		for i := range 512 {
			st := item.NewStack(block.Cobblestone{}, 1).WithValue("variant", int32(i))
			tx.SetBlock(cube.Pos{1 + i%8, 64 + i/8%8, i / 64}, Drawer{Facing: cube.South, Item: st, Count: 64}, nil)
		}
		if len(Network(tx, ctl)) != 512 {
			b.Fatal("incomplete network")
		}
		b.Run("Contents", func(b *testing.B) {
			for b.Loop() {
				if list, _ := Contents(tx, ctl); len(list) != 512 {
					b.Fatal(len(list))
				}
			}
		})
		b.Run("Peek64", func(b *testing.B) {
			for b.Loop() {
				for range 64 {
					if ControllerPeek(tx, ctl, nil).Count() != 64 {
						b.Fatal("peek")
					}
				}
			}
		})
		b.Run("Discover", func(b *testing.B) {
			for b.Loop() {
				invalidateNetworks(s)
				ControllerPeek(tx, ctl, nil)
			}
		})
	})
}

func TestDrawerBucketsKeepDistinctTagsAndMergeEqualStacks(t *testing.T) {
	s := perfSession(t)
	s.World.Do(func(tx *world.Tx) {
		ctl := cube.Pos{0, 64, 0}
		tx.SetBlock(ctl, machine.New(machine.KindDrawerController), nil)
		a := item.NewStack(block.Stone{}, 1).WithValue("n", int32(1))
		b := item.NewStack(block.Stone{}, 1).WithValue("n", "1")
		for i, st := range []item.Stack{a, b, a} {
			tx.SetBlock(cube.Pos{i + 1, 64, 0}, Drawer{Facing: cube.South, Item: st, Count: 20}, nil)
		}
		list, n := Contents(tx, ctl)
		if n != 3 || len(list) != 2 || list[0].Count != 40 || list[1].Count != 20 {
			t.Fatal(list)
		}
		if got := ControllerExtract(tx, ctl, a, 35); got.Count() != 35 {
			t.Fatal(got)
		}
		list, _ = Contents(tx, ctl)
		if len(list) != 2 || list[0].Count != 20 || !list[0].Item.Comparable(b) || list[1].Count != 5 {
			t.Fatal(list)
		}
	})
}
