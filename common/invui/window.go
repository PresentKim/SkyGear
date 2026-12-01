package invui

import (
	"slices"
	"sync"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/google/uuid"
	"github.com/presentkim/skygear/common/chestui"
)

// window is the menu window of a player: its storage, what a press on a
// slot runs and what closing it runs.
type window struct {
	st *chestui.Storage

	mu    sync.Mutex
	open  bool
	quiet bool
	drop  bool
	// stale is set once a drop or a take to the cursor reached the open
	// window: the client then empties #hover_text of all its slots until a
	// new window opens.
	stale   bool
	layouts []string
	// pressed are the screen's slots of the window's slots (Place).
	pressed map[int]int
	press   func(p *player.Player, tx *world.Tx, slot int)
	closed  func(p *player.Player, tx *world.Tx)
}

var windows = struct {
	sync.Mutex
	m map[uuid.UUID]*window
}{m: map[uuid.UUID]*window{}}

func windowOf(p *player.Player) *window {
	windows.Lock()
	defer windows.Unlock()
	w := windows.m[p.UUID()]
	if w == nil {
		w = &window{st: chestui.NewStorage(WindowSize, Marker)}
		w.st.Inventory().Handle(handler{w})
		w.st.CloseWithClient()
		windows.m[p.UUID()] = w
	}
	return w
}

// Forget drops the window of the player id once it left.
func Forget(id uuid.UUID) {
	windows.Lock()
	w := windows.m[id]
	delete(windows.m, id)
	windows.Unlock()
	if w != nil {
		w.st.Discard()
	}
}

// Show puts items in the slots of p's menu window and opens it if it is not
// open, or opens it again when the window does not draw the layout of the
// key in items (see Title). items are the screen's slots: the window holds
// the ones its layout uses at their places (Place), every other slot of the
// layout's region emptied and the other regions kept. press runs with the
// screen's slot when p presses one, closed when p closes the window. It must
// run in p's transaction.
func Show(p *player.Player, items []item.Stack, press func(p *player.Player, tx *world.Tx, slot int), closed func(p *player.Player, tx *world.Tx)) {
	layout := ""
	if len(items) > SlotKey {
		layout = LayoutOf(items[SlotKey].CustomName())
	}
	drop := inventoryFull(p)
	w := windowOf(p)
	w.mu.Lock()
	open := w.open
	moved := open && (!slices.Contains(w.layouts, layout) || w.drop != drop || w.stale)
	w.mu.Unlock()
	if moved {
		Close(p)
		open = false
	}
	slots := map[int]item.Stack{}
	first, end := Region(layout)
	for i := first; i < end; i++ {
		slots[i] = item.Stack{}
	}
	pressed := map[int]int{}
	for v, it := range items {
		if at, ok := Place(layout, v); ok {
			slots[at], pressed[at] = it, v
		}
	}
	w.mu.Lock()
	w.press, w.closed, w.pressed = press, closed, pressed
	if !open {
		w.layouts = LayoutsFor(layout)
	}
	layouts := w.layouts
	w.mu.Unlock()
	inv := w.st.Inventory()
	w.st.Batch(func() {
		for at, it := range slots {
			if old, _ := inv.Item(at); !same(old, it) {
				_ = inv.SetItem(at, it)
			}
		}
	})
	if open {
		return
	}
	w.show(p, layouts, drop)
}

// reopen opens p's window again with its slots as they are.
func (w *window) reopen(p *player.Player) {
	Close(p)
	w.mu.Lock()
	layouts := w.layouts
	w.mu.Unlock()
	w.show(p, layouts, inventoryFull(p))
}

func (w *window) show(p *player.Player, layouts []string, drop bool) {
	w.mu.Lock()
	w.open, w.quiet, w.drop, w.stale = true, false, drop, false
	w.mu.Unlock()
	title := Title(layouts)
	if drop {
		title += DropMark
	}
	w.st.SetTitle(title)
	w.st.Open(p, func(p *player.Player, tx *world.Tx) {
		w.mu.Lock()
		w.open = false
		quiet, closed := w.quiet, w.closed
		w.mu.Unlock()
		if !quiet && closed != nil && p != nil {
			closed(p, tx)
		}
	})
}

// Close closes p's menu window without running its closed function. It
// must run in p's transaction.
func Close(p *player.Player) {
	windows.Lock()
	w := windows.m[p.UUID()]
	windows.Unlock()
	if w == nil {
		return
	}
	w.mu.Lock()
	open := w.open
	w.quiet = true
	w.mu.Unlock()
	if open {
		chestui.Close(p)
	}
}

// Open reports whether p has the menu window open.
func Open(p *player.Player) bool {
	windows.Lock()
	w := windows.m[p.UUID()]
	windows.Unlock()
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.open
}

func inventoryFull(p *player.Player) bool {
	for _, it := range p.Inventory().Slots() {
		if it.Empty() {
			return false
		}
	}
	return true
}

func same(a, b item.Stack) bool {
	if a.Empty() || b.Empty() {
		return a.Empty() == b.Empty()
	}
	return a.Comparable(b) && a.Count() == b.Count() && a.CustomName() == b.CustomName()
}

// handler keeps every item in place: taking a slot's item (the quick move a
// slot button sends) or dropping it is a press of the slot. A window a drop
// reached, or any press of a window opened with DropMark, opens again unless
// the press opened a new one.
type handler struct{ w *window }

func (h handler) HandleTake(ctx *inventory.Context, slot int, _ item.Stack) {
	h.press(ctx, slot, false)
}
func (h handler) HandleDrop(ctx *inventory.Context, slot int, _ item.Stack) {
	h.press(ctx, slot, true)
}
func (h handler) HandlePlace(ctx *inventory.Context, _ int, _ item.Stack) { ctx.Cancel() }

func (h handler) press(ctx *inventory.Context, slot int, drop bool) {
	ctx.Cancel()
	p, ok := ctx.Val().(*player.Player)
	if !ok {
		return
	}
	p.H().Do(func(tx *world.Tx, e world.Entity) {
		p := e.(*player.Player)
		h.w.mu.Lock()
		h.w.stale = h.w.stale || drop || h.w.drop
		press := h.w.press
		v, ok := h.w.pressed[slot]
		h.w.mu.Unlock()
		if press != nil && ok {
			press(p, tx, v)
		}
		h.w.mu.Lock()
		again := h.w.open && h.w.stale
		h.w.mu.Unlock()
		if again {
			h.w.reopen(p)
		}
	})
}
