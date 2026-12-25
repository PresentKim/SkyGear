// Package invext owns the extra slots in the client's player inventory.
// Indices are absolute (shared with JSON UI), never offsets into saved data.
package invext

import (
	"fmt"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/google/uuid"
)

// First is the first index outside the saved player inventory.
const First = 36

// Layout is built once at startup. Keep permanent buttons contiguous before
// conditional sources: an empty gap would attract the client's quick moves.
type Layout struct {
	buttons []session.ExtendedSlot
	sources []func(*world.Tx, cube.Pos) []*inventory.Inventory
	end     int
}

// Next returns the first unreserved absolute slot.
func (l *Layout) Next() int { return max(First, l.end) }

func (l *Layout) reserve(index, size int) {
	if size <= 0 || index != l.Next() || size > 256-index {
		panic(fmt.Sprintf("invalid inventory extension range %d+%d, next slot %d", index, size, l.Next()))
	}
	l.end = index + size
}

// Button reserves an immovable full two-stack. Only drop-one invokes press.
func (l *Layout) Button(index int, icon world.Item, press func(*world.Tx, session.Controllable)) {
	it := item.NewStack(icon, 2)
	if len(l.sources) > 0 || press == nil || it.MaxCount() != 2 {
		panic("invalid inventory button")
	}
	l.reserve(index, 1)
	l.buttons = append(l.buttons, session.ExtendedSlot{Icon: it, Press: press})
}

// Crafting reserves the variable-length suffix once. Providers share its
// budget in order, without holes. They run on open, refresh and each request.
func (l *Layout) Crafting(index, size int, find ...func(*world.Tx, cube.Pos) []*inventory.Inventory) {
	if len(l.sources) > 0 || len(find) == 0 {
		panic("expected one crafting suffix")
	}
	for _, f := range find {
		if f == nil {
			panic("missing crafting provider")
		}
	}
	l.reserve(index, size)
	l.sources = append(l.sources, find...)
}

// New creates one player's extension with stable, distinct network IDs and NBT.
func (l *Layout) New() session.InventoryExtension {
	buttons := make([]session.ExtendedSlot, len(l.buttons), l.Next()-First)
	for i, b := range l.buttons {
		b.Icon = item.NewStack(b.Icon.Item(), 2).WithValue("invext", uuid.NewString())
		buttons[i] = b
	}
	return func(tx *world.Tx, table *cube.Pos) []session.ExtendedSlot {
		clear(buttons[len(buttons):cap(buttons)])
		if table == nil {
			return buttons
		}
		slots := buttons
		seen := map[*inventory.Inventory]bool{}
		for _, src := range l.sources {
			for _, inv := range src(tx, *table) {
				if inv == nil || seen[inv] {
					continue
				}
				seen[inv] = true
				for i := range min(cap(slots)-len(slots), inv.Size()) {
					slots = append(slots, session.ExtendedSlot{Inventory: inv, Slot: i})
				}
				if len(slots) == cap(slots) {
					return slots
				}
			}
		}
		return slots
	}
}
