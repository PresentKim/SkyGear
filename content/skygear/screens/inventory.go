package screens

import (
	"errors"
	"strconv"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/invext"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/handwork"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/machine"
)

// Keep button indices in sync with sg_quick.json.
func linkedInventory() session.InventoryExtension {
	var l invext.Layout
	sortIcon := machine.Button{Icon: "sort"}
	l.Button(36, sortIcon, func(_ *world.Tx, c session.Controllable) { handwork.SortBackpack(c.(*player.Player)) })
	l.Button(37, sortIcon, sortOpen)
	// Keep the selected face per player. Resolve it and the physical slots
	// in the same transaction, including when two chests have equal size.
	var face cube.Face
	l.Crafting(l.Next(), 54, func(tx *world.Tx, table cube.Pos) []*inventory.Inventory {
		inv, side := adjacentChest(tx, table)
		face = side
		if inv == nil {
			return nil
		}
		return []*inventory.Inventory{inv}
	})
	base := l.New()
	const marker = 37 - invext.First
	buttons := base(nil, nil)
	original := buttons[marker].Icon
	icon := original
	last := 0
	var lastFace cube.Face
	return func(tx *world.Tx, table *cube.Pos) []session.ExtendedSlot {
		slots := base(tx, table)
		n := len(slots) - len(buttons)
		if n != last || (n > 0 && face != lastFace) {
			icon = original
			if n > 0 {
				// refreshTail compares network IDs, which renaming alone preserves.
				icon = original.Grow(0).WithCustomName("sg_linked_" + strconv.Itoa(n) + "_" + face.String())
			}
			last, lastFace = n, face
		}
		slots[marker].Icon = icon
		return slots
	}
}

func subscribeInventory() {
	core.Join.On(core.Normal, "screens.inventory", func(e core.Presence) {
		sess := sghook.Session(e.P)
		sess.SetInventoryExtension(e.Tx, linkedInventory())
		var last time.Time
		sess.HandleCraftRejection(func(c session.Controllable, err error) {
			if time.Since(last) < 2*time.Second {
				return
			}
			last = time.Now()
			key := "craft.retry"
			switch {
			case errors.Is(err, session.ErrCraftMaterials):
				key = "craft.materials"
			case errors.Is(err, session.ErrCraftShape):
				key = "craft.shape"
			case errors.Is(err, session.ErrCraftSpace):
				key = "craft.space"
			}
			p := c.(*player.Player)
			ui.Notify(p, "%s", i18n.T(i18n.Of(p), key))
		})
	})
	core.Leave.On(core.Normal, "screens.inventory", func(e core.Presence) {
		sghook.Session(e.P).HandleCraftRejection(nil)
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

func adjacentChest(tx *world.Tx, table cube.Pos) (*inventory.Inventory, cube.Face) {
	s, ok := core.Of(tx)
	if !ok || !island.CanBuild(s, table) {
		return nil, 0
	}
	if _, ok := tx.Block(table).(block.CraftingTable); !ok {
		return nil, 0
	}
	// Face constants are ordered differently from the clockwise Faces().
	for face := cube.FaceDown; face <= cube.FaceEast; face++ {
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
		return inv, face
	}
	return nil, 0
}

func accessible(s *core.Session, tx *world.Tx, pos cube.Pos) bool {
	lid, ok := tx.Block(pos.Side(cube.FaceUp)).(block.LightDiffuser)
	return ok && lid.LightDiffusionLevel() <= 2 && island.CanBuild(s, pos)
}
