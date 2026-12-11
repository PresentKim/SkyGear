package conduit

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/fluidnet"
	"github.com/presentkim/skygear/content/skygear/network"
)

// TestPlaceBreakByAnyCause: a plain SetBlock puts a bundle in the grid and
// Air takes it out, with no player and no tick.
func TestPlaceBreakByAnyCause(t *testing.T) {
	s := refreshSession(t)
	pos := cube.Pos{3, 64, 3}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(pos, Bundle{Energy: 1, Item: 1, Fluid: 1}, nil)
		network.Energy(s).Step(tx, 4)
		network.Fluids(s).Step(tx)
		network.Items(s).Step(tx)
		if network.Energy(s).Conduits() != 1 || network.Fluids(s).Conduits() != 1 || network.Items(s).Conduits() != 1 {
			t.Fatalf("placed: %d %d %d", network.Energy(s).Conduits(), network.Fluids(s).Conduits(), network.Items(s).Conduits())
		}
		if got := tx.SecondLayer(pos); got != (Bundle{Fluid: 1}) {
			t.Fatalf("layer 1 %#v after SetBlock, want the fluid conduit", got)
		}
		tx.SetBlock(pos, block.Air{}, nil)
		network.Energy(s).Step(tx, 4)
		if network.Energy(s).Conduits() != 0 || network.Fluids(s).Conduits() != 0 || network.Items(s).Conduits() != 0 {
			t.Fatalf("broken: %d %d %d", network.Energy(s).Conduits(), network.Fluids(s).Conduits(), network.Items(s).Conduits())
		}
		if _, ok := tx.Block(pos).(block.Air); !ok {
			t.Fatalf("layer 0 %#v after break, want air", tx.Block(pos))
		}
		if _, ok := tx.SecondLayer(pos).(block.Air); !ok {
			t.Fatalf("layer 1 %#v after break, want air", tx.SecondLayer(pos))
		}
	})
}

// TestReplacedBundleClearsSecondLayer: a block set over a bundle takes its
// look off layer 1, and a bundle that loses its energy and item conduits is
// drawn on layer 0 alone.
func TestReplacedBundleClearsSecondLayer(t *testing.T) {
	s := refreshSession(t)
	pos := cube.Pos{3, 64, 3}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(pos, Bundle{Item: 1, Net: 1}, nil)
		if _, ok := tx.SecondLayer(pos).(Bundle); !ok {
			t.Fatalf("layer 1 %#v, want the network conduit", tx.SecondLayer(pos))
		}
		b := tx.Block(pos).(Bundle)
		b.Item = 0
		tx.SetBlock(pos, b, nil)
		if _, ok := tx.SecondLayer(pos).(block.Air); !ok {
			t.Fatalf("layer 1 %#v with the network conduit alone, want air", tx.SecondLayer(pos))
		}
		b = tx.Block(pos).(Bundle)
		b.Item = 1
		tx.SetBlock(pos, b, nil)
		tx.SetBlock(pos, block.Stone{}, nil)
		if _, ok := tx.SecondLayer(pos).(block.Air); !ok {
			t.Fatalf("layer 1 %#v under stone, want air", tx.SecondLayer(pos))
		}
	})
}

// TestLegacyBundleLoadsAsStates: a bundle of the one old state is set again
// as its Bundle when its column loads, keeping its share.
func TestLegacyBundleLoadsAsStates(t *testing.T) {
	s := refreshSession(t)
	pos := cube.Pos{3, 64, 3}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(pos, legacyBundle{Bundle{Item: 1, Fluid: 1, Buf: &BufCell{FluidKind: int(fluidnet.Water), Fluid: 300}}}, nil)
		LoadColumn(s, tx, map[cube.Pos]world.Block{pos: tx.Block(pos)})
		b, ok := tx.Block(pos).(Bundle)
		if !ok || b.Item != 1 || b.Fluid != 1 {
			t.Fatalf("block %#v, want the bundle", tx.Block(pos))
		}
		if name, _ := b.EncodeBlock(); name != bundleNames[0] {
			t.Fatalf("name %s", name)
		}
		if got := tx.SecondLayer(pos); got != (Bundle{Fluid: 1}) {
			t.Fatalf("layer 1 %#v, want the fluid conduit", got)
		}
		if k, a, _, _ := network.Fluids(s).Buffer(pos); k != fluidnet.Water || a != 300 {
			t.Fatalf("fluid %v %d", k, a)
		}
	})
}

// TestConnectionChangeKeepsCellAndGrid: new connection bits do not place or
// remove, and keep the same cell.
func TestConnectionChangeKeepsCellAndGrid(t *testing.T) {
	s := refreshSession(t)
	pos := cube.Pos{3, 64, 3}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(pos, Bundle{Energy: 1, Buf: &BufCell{Energy: 150}}, nil)
		cell := tx.Block(pos).(Bundle).Buf
		b := tx.Block(pos).(Bundle)
		b.EConn = 3
		tx.SetBlock(pos, b, nil)
		if tx.Block(pos).(Bundle).Buf != cell {
			t.Fatal("cell changed")
		}
		if a, _, _ := network.Energy(s).Buffer(pos); a != 150 {
			t.Fatalf("buffer %d, want 150", a)
		}
	})
}

// TestCopiedBundleGetsOwnCell: a bundle value copied to a second position
// never shares the cell.
func TestCopiedBundleGetsOwnCell(t *testing.T) {
	s := refreshSession(t)
	p1, p2 := cube.Pos{3, 64, 3}, cube.Pos{8, 64, 8}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(p1, Bundle{Energy: 1, Buf: &BufCell{Energy: 100}}, nil)
		tx.SetBlock(p2, tx.Block(p1), nil)
		c1, c2 := tx.Block(p1).(Bundle).Buf, tx.Block(p2).(Bundle).Buf
		if c1 == nil || c2 == nil || c1 == c2 {
			t.Fatalf("cells %p %p", c1, c2)
		}
		if c2.Energy != 0 {
			t.Fatalf("copy kept %d", c2.Energy)
		}
	})
}

// TestNBTOldSaveZero: a save without EBuf, FKind, FBuf reads as 0.
func TestNBTOldSaveZero(t *testing.T) {
	b := Bundle{}.DecodeNBT(map[string]any{"Energy": int32(1)}).(Bundle)
	if b.Energy != 1 || b.Buf == nil || *b.Buf != (BufCell{}) {
		t.Fatalf("%+v %v", b, b.Buf)
	}
	b.Buf.Energy, b.Buf.FluidKind, b.Buf.Fluid = 7, 2, 9
	got := Bundle{}.DecodeNBT(b.EncodeNBT()).(Bundle)
	if *got.Buf != (BufCell{7, 2, 9}) {
		t.Fatalf("%+v", got.Buf)
	}
}

// TestUnloadReloadConserves: the buffer of a network survives its column
// going away and coming back.
func TestUnloadReloadConserves(t *testing.T) {
	s := refreshSession(t)
	s.World.Do(func(tx *world.Tx) {
		entities := map[cube.Pos]world.Block{}
		for x := 3; x < 6; x++ {
			pos := cube.Pos{x, 64, 3}
			tx.SetBlock(pos, Bundle{Energy: 1, Fluid: 1, Buf: &BufCell{Energy: 200, FluidKind: int(fluidnet.Water), Fluid: 300}}, nil)
			entities[pos] = tx.Block(pos)
		}
		if a, c, _ := network.Energy(s).Buffer(cube.Pos{4, 64, 3}); a != 600 || c != 600 {
			t.Fatalf("before: %d/%d", a, c)
		}
		UnloadColumn(s, tx, entities)
		if network.Energy(s).Conduits() != 0 {
			t.Fatal("still in the grid")
		}
		e, f := 0, 0
		for _, b := range entities {
			e += b.(Bundle).Buf.Energy
			f += b.(Bundle).Buf.Fluid
		}
		if e != 600 || f != 900 {
			t.Fatalf("written %d %d", e, f)
		}
		LoadColumn(s, tx, entities)
		if a, c, _ := network.Energy(s).Buffer(cube.Pos{4, 64, 3}); a != 600 || c != 600 {
			t.Fatalf("after: %d/%d", a, c)
		}
		if k, a, _, _ := network.Fluids(s).Buffer(cube.Pos{4, 64, 3}); k != fluidnet.Water || a != 900 {
			t.Fatalf("after fluid: %v %d", k, a)
		}
		if _, ok := tx.SecondLayer(cube.Pos{4, 64, 3}).(Bundle); !ok {
			t.Fatal("no fluid conduit on layer 1 after load")
		}
	})
}

// TestWriteSharesMarksChanged: WriteShares copies the grid shares to the cells.
func TestWriteSharesMarksChanged(t *testing.T) {
	s := refreshSession(t)
	s.World.Do(func(tx *world.Tx) {
		pos := cube.Pos{3, 64, 3}
		tx.SetBlock(pos, Bundle{Energy: 1, Buf: &BufCell{Energy: 50}}, nil)
		tx.Block(pos).(Bundle).Buf.Energy = 0
		WriteShares(s, tx)
		if got := tx.Block(pos).(Bundle).Buf.Energy; got != 50 {
			t.Fatalf("cell %d, want 50", got)
		}
	})
}

// TestNoTicker: a bundle is not ticked.
func TestNoTicker(t *testing.T) {
	if _, ok := any(Bundle{}).(world.TickerBlock); ok {
		t.Fatal("Bundle is a world.TickerBlock")
	}
}

// TestLoadColumnDoesNotLoadNeighbour: loading a column whose bundle sits on the
// chunk border reads no neighbour column, so it cannot cascade; when the
// neighbour column loads later, the arms connect on both sides.
func TestLoadColumnDoesNotLoadNeighbour(t *testing.T) {
	s := refreshSession(t)
	a, b := cube.Pos{1599, 64, 3}, cube.Pos{1600, 64, 3} // chunks 99 and 100
	east, west := FaceIndex(cube.FaceEast), FaceIndex(cube.FaceWest)
	s.World.Do(func(tx *world.Tx) {
		// A plain SetBlock of a conduit would read (and load) the neighbour, so
		// the bundle is stored as the old state, which has no hook.
		tx.SetBlock(a, legacyBundle{Bundle{Energy: 1, Buf: &BufCell{}}}, nil)
		if _, loaded := tx.BlockLoaded(b); loaded {
			t.Fatal("neighbour column loaded before the test")
		}
		LoadColumn(s, tx, map[cube.Pos]world.Block{a: tx.Block(a)})
		if _, loaded := tx.BlockLoaded(b); loaded {
			t.Fatal("LoadColumn loaded the neighbour column")
		}
		if _, ok := tx.Block(a).(Bundle); !ok {
			t.Fatalf("block %#v after load, want the bundle", tx.Block(a))
		}

		tx.SetBlock(b, legacyBundle{Bundle{Energy: 1, Buf: &BufCell{}}}, nil)
		LoadColumn(s, tx, map[cube.Pos]world.Block{b: tx.Block(b)})
		if got := tx.Block(b).(Bundle).EConn; got&(1<<west) == 0 {
			t.Fatalf("new bundle EConn %b, want the west arm", got)
		}
		if got := tx.Block(a).(Bundle).EConn; got&(1<<east) == 0 {
			t.Fatalf("border bundle EConn %b, want the east arm", got)
		}
	})
}
