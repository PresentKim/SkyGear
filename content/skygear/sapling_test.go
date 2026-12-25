package skygear

import (
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/farm"
	"github.com/presentkim/skygear/content/skygear/island"
)

// TestStartIsland: a new save is a 3×3×3 island, bedrock at the bottom in the
// middle 2×2 of the chunk, with an oak tree in the middle.
func TestStartIsland(t *testing.T) {
	s := testSession(t)
	loadAround(s)
	s.World.Do(func(tx *world.Tx) {
		buildIsland(tx)
		for x := island.Centre - 1; x <= island.Centre+1; x++ {
			for z := island.Centre - 1; z <= island.Centre+1; z++ {
				if _, ok := tx.Block(cube.Pos{x, island.IslandY - 3, z}).(block.Bedrock); ok != (x <= 8 && z <= 8) {
					t.Fatalf("bedrock at %d,%d: %v", x, z, ok)
				}
				if _, ok := tx.Block(cube.Pos{x, island.IslandY - 1, z}).(block.Grass); !ok && (x != island.Centre || z != island.Centre) {
					t.Fatalf("no grass at %d,%d", x, z)
				}
			}
		}
		if _, ok := tx.Block(cube.Pos{island.Centre, island.IslandY, island.Centre}).(block.Log); !ok {
			t.Fatalf("no tree in the middle: %T", tx.Block(cube.Pos{island.Centre, island.IslandY, island.Centre}))
		}
		if _, ok := tx.Block(cube.Pos{island.Centre + 2, island.IslandY - 1, island.Centre}).(block.Air); !ok {
			t.Fatal("the island is wider than 3")
		}
		// A new save spawns on the grass beside the trunk, not inside it.
		*s.state = *newState()
		at := cube.PosFromVec3(s.Spawn())
		if _, ok := tx.Block(at.Side(cube.FaceDown)).(block.Grass); !ok {
			t.Fatalf("spawn %v stands on %T", at, tx.Block(at.Side(cube.FaceDown)))
		}
		if _, ok := tx.Block(at).(block.Air); !ok {
			t.Fatalf("spawn %v is inside %T", at, tx.Block(at))
		}
	})
}

// TestSaplingCommandCooldown: /묘목 gives a sapling once per 10 minutes.
func TestSaplingCommandCooldown(t *testing.T) {
	s := testSession(t)
	loadAround(s)
	h := spawnPlayer(s)
	withPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		now := time.Now()
		sapling := item.NewStack(block.Sapling{Type: block.OakSapling()}, 1)
		if err := farm.GiveSapling(s.Session, p, tx, now); err != nil || !p.Inventory().ContainsItem(sapling) {
			t.Fatalf("first sapling: %v", err)
		}
		if err := farm.GiveSapling(s.Session, p, tx, now.Add(9*time.Minute)); err == nil {
			t.Fatal("a second sapling within 10 minutes")
		}
		if err := farm.GiveSapling(s.Session, p, tx, now.Add(10*time.Minute)); err != nil || !p.Inventory().ContainsItem(sapling.Grow(1)) {
			t.Fatalf("sapling after 10 minutes: %v", err)
		}
	})
}

// TestCrouchGrowsSaplings: crouching again and again next to a sapling
// grows it into a tree.
func TestCrouchGrowsSaplings(t *testing.T) {
	s := testSession(t)
	loadAround(s)
	h := spawnPlayer(s)
	withPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		pos := cube.PosFromVec3(p.Position()).Add(cube.Pos{1, 0, 0})
		tx.SetBlock(pos.Side(cube.FaceDown), block.Dirt{}, nil)
		tx.SetBlock(pos, block.Sapling{Type: block.OakSapling()}, nil)
		for range 200 {
			farm.CrouchGrow(s.Session, p, tx)
			if _, ok := tx.Block(pos).(block.Sapling); !ok {
				break
			}
		}
		if _, ok := tx.Block(pos).(block.Log); !ok {
			t.Fatalf("sapling became %T after crouching", tx.Block(pos))
		}
	})
}
