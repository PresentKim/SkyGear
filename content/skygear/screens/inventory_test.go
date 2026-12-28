package screens

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/island"
)

func TestInventoryControls(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		table := cube.Pos{5, island.IslandY + 5, 5}
		island.StateOf(s.Session).Chunks = []island.ChunkPos{{0, 0}}
		tx.SetBlock(table, block.CraftingTable{}, nil)
		for _, side := range cube.HorizontalFaces() {
			tx.SetBlock(table.Side(side), block.NewChest(), nil)
		}
		tx.SetBlock(table.Side(cube.FaceUp), block.NewChest(), nil)
		ext := linkedInventory()
		for _, face := range []cube.Face{cube.FaceUp, cube.FaceNorth, cube.FaceSouth, cube.FaceWest, cube.FaceEast} {
			pos := table.Side(face)
			chest := tx.Block(pos).(block.Chest).Inventory(tx, pos)
			slots := ext(tx, &table)
			if len(slots) != 29 || slots[1].Icon.CustomName() != "sg_linked_27_"+face.String() {
				t.Fatalf("expected only the %s chest, got %d slots and %q", face, len(slots), slots[1].Icon.CustomName())
			}
			for i, slot := range slots[2:] {
				if slot.Inventory != chest || slot.Slot != i {
					t.Fatalf("wrong inventory or index for %s slot %d", face, i)
				}
			}
			if face == cube.FaceNorth {
				tx.SetBlock(pos.Side(cube.FaceUp), block.Dirt{}, nil)
			} else {
				tx.SetBlock(pos, nil, nil)
			}
		}
		if n := len(ext(tx, &table)); n != 2 {
			t.Fatalf("blocked chest: %d", n)
		}
		if got := ext(tx, nil)[1].Icon.CustomName(); got != "" {
			t.Fatalf("stale marker after closing %q", got)
		}
		tx.SetBlock(table, nil, nil)
		if n := len(ext(tx, &table)); n != 2 {
			t.Fatalf("missing table: %d", n)
		}
		inv := p.Inventory()
		held := item.NewStack(item.Stick{}, 7)
		_ = inv.SetItem(0, held)
		sword := item.NewStack(item.Sword{Tier: item.ToolTierIron}, 1)
		for i, it := range []item.Stack{sword, sword.Damage(7), held, held.WithValue("variant", 1), held} {
			_ = inv.SetItem(20+i, it)
		}
		ext(tx, nil)[0].Press(tx, p)
		slots := inv.Slots()
		if !slots[0].Equal(held) || !slots[9].Equal(sword) || !slots[10].Equal(sword.Damage(7)) || slots[11].Count() != 14 || !slots[12].Equal(held.WithValue("variant", 1)) || !slots[20].Empty() {
			t.Fatal("hotbar, durability, metadata or counts changed")
		}
	})
}
