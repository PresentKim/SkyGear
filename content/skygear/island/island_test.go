package island_test

import (
	"slices"
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/textfmt"
)

func TestChunkRules(t *testing.T) {
	s := coretest.Session(t)
	if !island.CanBuild(s.Session, cube.Pos{-16, 64, -16}) || !island.CanBuild(s.Session, cube.Pos{31, 64, 31}) {
		t.Fatal("a new island must cover the 3×3 chunks around the first")
	}
	if island.CanBuild(s.Session, cube.Pos{32, 64, 0}) || island.CanBuild(s.Session, cube.Pos{-17, 64, 0}) {
		t.Fatal("blocks outside owned chunks must be protected")
	}
	cands := island.Purchasable(s.Session)
	if len(cands) != 12 || !slices.Contains(cands, island.ChunkPos{2, 1}) || slices.Contains(cands, island.ChunkPos{2, 2}) {
		t.Fatalf("purchasable = %v, want the 12 edge neighbours", cands)
	}
	// The island grows up to islandRadius chunks from the centre; bought
	// chunks are kept loaded.
	var kept []island.ChunkPos
	island.SetKeep(s.Session, func(_ *world.Tx, c island.ChunkPos) { kept = append(kept, c) })
	island.StateOf(s.Session).Chunks = append(island.StateOf(s.Session).Chunks, island.ChunkPos{island.Radius, 0})
	for _, c := range island.Purchasable(s.Session) {
		if c[0] > island.Radius {
			t.Fatalf("chunk %v outside the island radius is purchasable", c)
		}
	}
	island.KeepLoaded(s.Session, nil, island.ChunkPos{5, 0})
	if len(kept) != 1 {
		t.Fatal("bought chunk not kept loaded")
	}
	if island.ChunkCost(9).Count != 64 || island.ChunkCost(12).Count != 64 || island.ChunkCost(13).Count != 128 {
		t.Fatalf("chunk costs %v %v %v", island.ChunkCost(9), island.ChunkCost(12), island.ChunkCost(13))
	}
}

// TestOldSaveKeepsItsChunks: a save from when the island started with one
// chunk is not given the chunks around it.
func TestOldSaveKeepsItsChunks(t *testing.T) {
	s := coretest.SessionOver(t, []byte(`{"chunks":[[0,0],[1,0]],"home":[8.5,8.5]}`), nil)
	if got := island.StateOf(s.Session).Chunks; !slices.Equal(got, []island.ChunkPos{{0, 0}, {1, 0}}) {
		t.Fatalf("chunks = %v", got)
	}
}

// TestCentreBedrock: the 3×3 bedrock of an older save is left only in the
// middle 2×2 of the chunk, and what the players built stays.
func TestCentreBedrock(t *testing.T) {
	for _, low := range []int{7, 0} {
		s := coretest.Session(t)
		coretest.LoadAround(s)
		s.World.Do(func(tx *world.Tx) {
			for x := low; x < low+3; x++ {
				for z := low; z < low+3; z++ {
					tx.SetBlock(cube.Pos{x, island.BedrockY, z}, block.Bedrock{}, nil)
				}
			}
			built := cube.Pos{10, island.BedrockY, 8}
			tx.SetBlock(built, block.Planks{}, nil)
			if low == 0 {
				built = cube.Pos{8, island.BedrockY, 8}
				tx.SetBlock(built, block.Planks{}, nil)
			}
			for range 2 { // the second run changes nothing
				island.CentreBedrock(tx)
				for x := range 16 {
					for z := range 16 {
						pos := cube.Pos{x, island.BedrockY, z}
						_, got := tx.Block(pos).(block.Bedrock)
						if want := island.IsBedrock(x, z) && pos != built; got != want {
							t.Fatalf("island at %d: bedrock at %d,%d = %v, want %v", low, x, z, got, want)
						}
						if x >= low && x < low+3 && z >= low && z < low+3 && !got {
							if _, ok := tx.Block(pos).(block.Dirt); !ok {
								t.Fatalf("island at %d: %T at %d,%d, want dirt", low, tx.Block(pos), x, z)
							}
						}
					}
				}
				if _, ok := tx.Block(built).(block.Planks); !ok {
					t.Fatalf("island at %d: the built block became %T", low, tx.Block(built))
				}
			}
		})
	}
}

func TestLostAndFound(t *testing.T) {
	s := coretest.Session(t)
	s.World.Do(func(tx *world.Tx) {
		l := world.NewLoader(2, s.World, world.NopViewer{})
		l.Move(tx, mgl64.Vec3{})
		l.Load(tx, 50)
		tx.AddEntity(entity.NewItem(world.EntitySpawnOpts{Position: mgl64.Vec3{0, -70, 0}}, item.NewStack(item.Diamond{}, 3)))
		tx.AddEntity(entity.NewItem(world.EntitySpawnOpts{Position: mgl64.Vec3{5, -70, 0}}, item.NewStack(item.Apple{}, 1)))
	})
	for range 20 {
		s.World.AdvanceTick()
	}
	island.AddLost(s.Session, item.NewStack(item.Diamond{}, 2))
	if len(island.StateOf(s.Session).Lost) != 2 {
		t.Fatalf("lost entries = %d, want 2 (diamonds merged, apple)", len(island.StateOf(s.Session).Lost))
	}
	if top := island.StateOf(s.Session).Lost[0]; top.Count != 5 {
		t.Fatalf("most recent entry count = %d, want 5 diamonds", top.Count)
	}
	s.Clock.Advance(19 * time.Minute)
	island.AddLost(s.Session, item.NewStack(item.Apple{}, 1))
	s.Clock.Advance(2 * time.Minute)
	island.PurgeLost(s.Session)
	if len(island.StateOf(s.Session).Lost) != 1 || island.StateOf(s.Session).Lost[0].Count != 2 {
		t.Fatalf("after a day only the recently dropped apples remain, got %+v", island.StateOf(s.Session).Lost)
	}
}

func TestNearestBlockColumn(t *testing.T) {
	s := coretest.Session(t)
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(cube.Pos{3, 63, 0}, block.Stone{}, nil)
		tx.SetBlock(cube.Pos{-10, 63, 0}, block.Stone{}, nil)
		x, z, ok := island.NearestBlockColumn(s.Session, tx, 7, 1)
		if !ok || x != 3 || z != 0 {
			t.Fatalf("nearest = %d %d %v, want 3 0", x, z, ok)
		}
	})
}

func TestFormatInt(t *testing.T) {
	for v, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -12400: "-12,400"} {
		if got := textfmt.Int(v); got != want {
			t.Errorf("formatInt(%d) = %q, want %q", v, got, want)
		}
	}
}
