package screens

import (
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/invext"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/handwork"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/machine"
)

// Keep button indices in sync with sg_quick.json.
func inventoryLayout() *invext.Layout {
	var l invext.Layout
	icon := machine.Button{Icon: "sort"}
	l.Button(36, icon, func(_ *world.Tx, c session.Controllable) { handwork.SortBackpack(c.(*player.Player)) })
	l.Button(37, icon, sortOpen)
	l.Crafting(l.Next(), 128, adjacentChests)
	return &l
}

func subscribeInventory() {
	layout := inventoryLayout()
	core.Join.On(core.Normal, "screens.inventory", func(e core.Presence) {
		sghook.Session(e.P).SetInventoryExtension(e.Tx, layout.New())
	})
	core.Leave.On(core.Normal, "screens.inventory", func(e core.Presence) {
		sghook.Session(e.P).SetInventoryExtension(e.Tx, nil)
	})
}

// Menu and machine windows also use chest packets. Require the actual
// block inventory, never reorder virtual controls or restricted slots.
func sortOpen(tx *world.Tx, c session.Controllable) {
	p := c.(*player.Player)
	inv, pos := sghook.OpenInventory(sghook.Session(p))
	if inv == nil {
		return
	}
	b := tx.Block(pos)
	switch b.(type) {
	case block.Chest, block.Barrel, block.ShulkerBox:
		if b.(block.Container).Inventory(tx, pos) == inv {
			handwork.SortInventory(inv)
		}
	case block.EnderChest:
		if p.EnderChestInventory() == inv {
			handwork.SortInventory(inv)
		}
	}
}

func adjacentChests(tx *world.Tx, table cube.Pos) []*inventory.Inventory {
	s, ok := core.Of(tx)
	if !ok || !island.CanBuild(s, table) {
		return nil
	}
	if _, ok := tx.Block(table).(block.CraftingTable); !ok {
		return nil
	}
	var out []*inventory.Inventory
	for _, face := range cube.Faces() {
		pos := table.Side(face)
		chest, ok := tx.Block(pos).(block.Chest)
		if !ok || !accessible(s, tx, pos) {
			continue
		}
		inv := chest.Inventory(tx, pos)
		if chest.Paired() {
			// Check the other lid and island boundary as well.
			allowed := false
			for _, side := range cube.HorizontalFaces() {
				other := pos.Side(side)
				if half, ok := tx.Block(other).(block.Chest); ok && half.Paired() && half.Inventory(tx, other) == inv {
					allowed = accessible(s, tx, other)
					break
				}
			}
			if !allowed {
				continue
			}
		}
		out = append(out, inv)
	}
	return out
}

func accessible(s *core.Session, tx *world.Tx, pos cube.Pos) bool {
	lid, ok := tx.Block(pos.Side(cube.FaceUp)).(block.LightDiffuser)
	return ok && lid.LightDiffusionLevel() <= 2 && island.CanBuild(s, pos)
}
