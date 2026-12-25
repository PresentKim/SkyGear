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
		ext := linkedInventory(inventoryLayout())
		if got := ext(tx, &table)[1].Icon.CustomName(); got != "sg_linked_126" {
			t.Fatalf("capped empty chest marker %q", got)
		}
		if n := len(ext(tx, &table)); n != 128 {
			t.Fatalf("buttons and capped sources: %d", n)
		}
		tx.SetBlock(table.Side(cube.FaceNorth).Side(cube.FaceUp), block.Dirt{}, nil)
		if n := len(ext(tx, &table)); n != 110 {
			t.Fatalf("blocked chest: %d", n)
		}
		if got := ext(tx, &table)[1].Icon.CustomName(); got != "sg_linked_108" {
			t.Fatalf("blocked lid marker %q", got)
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
