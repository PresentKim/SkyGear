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
	// hidden is set while the client sees slot RoomSlot of the player's
	// inventory empty (keepRoom).
	hidden bool
	// stale is set once a drop reached the open window: the client then
	// empties #hover_text of all its slots until a new window opens.
	stale   bool
	layouts []string
	// A page can change without reopening the chest.
	page, chest uint64
	layout      string
	size        int
	press       func(p *player.Player, tx *world.Tx, slot int)
	closed      func(p *player.Player, tx *world.Tx)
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
		w.st.PairItems()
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
	w := windowOf(p)
	w.mu.Lock()
	open := w.open
	moved := open && (!slices.Contains(w.layouts, layout) || w.stale)
	w.mu.Unlock()
	if moved {
		Close(p)
		open = false
	}
	w.mu.Lock()
	w.page++
	w.layout, w.size = layout, len(items)
	w.press, w.closed = press, closed
	if !open {
		w.layouts = LayoutsFor(layout)
	}
	layouts := w.layouts
	w.mu.Unlock()
	w.refresh(layout, items)
	w.keepRoom(p)
	if open {
		return
	}
	w.show(p, layouts)
}

// refresh walks the same slot lists used by the pack generator. Leave the
// other regions intact (the lobby can stay behind an overlay).
func (w *window) refresh(layout string, items []item.Stack) {
	inv := w.st.Inventory()
	write := func(at, v int) {
		var it item.Stack
		if v < len(items) {
			it = items[v]
		}
		if old, _ := inv.Item(at); !same(old, it) {
			_ = inv.SetItem(at, it)
		}
	}
	update := func() {
		for at, v := range Common {
			if v < len(items) {
				write(at, v)
			}
		}
		first, _ := Region(layout)
		for i, v := range own[layout] {
			write(first+i, v)
		}
	}
	key, _ := Place(layout, SlotKey)
	if old, _ := inv.Item(key); len(items) > SlotKey && !old.Empty() && same(old, items[SlotKey]) {
		w.st.BatchSlots(update)
	} else {
		w.st.Batch(update)
	}
}

// reopen opens p's window again with its slots as they are.
func (w *window) reopen(p *player.Player) {
	Close(p)
	w.mu.Lock()
	layouts := w.layouts
	w.mu.Unlock()
	w.show(p, layouts)
	w.keepRoom(p)
}

func (w *window) show(p *player.Player, layouts []string) {
	w.mu.Lock()
	w.chest++
	w.open, w.quiet, w.stale = true, false, false
	w.mu.Unlock()
	w.st.SetTitle(Title(layouts))
	w.st.Open(p, func(p *player.Player, tx *world.Tx) {
		w.mu.Lock()
		w.open = false
		quiet, closed := w.quiet, w.closed
		w.mu.Unlock()
		if p != nil {
			w.unhide(p)
		}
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
// reached opens again unless the press opened a new one.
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
	h.w.pressSlots(p.H(), []menuPress{{slot, drop}})
}

type menuPress struct {
	slot int
	drop bool
}

// Capture the page before scheduling. A second request in the same packet
// must never activate the next page's button at the same physical slot.
func (w *window) pressSlots(h *world.EntityHandle, presses []menuPress) {
	w.mu.Lock()
	page, chest := w.page, w.chest
	w.mu.Unlock()
	h.Do(func(tx *world.Tx, e world.Entity) {
		p := e.(*player.Player)
		for _, input := range presses {
			w.dispatch(p, tx, page, chest, input)
		}
		w.mu.Lock()
		again := w.open && w.stale
		w.mu.Unlock()
		if again {
			w.reopen(p)
		}
	})
}

func (w *window) dispatch(p *player.Player, tx *world.Tx, page, chest uint64, input menuPress) {
	w.mu.Lock()
	if !w.open || w.quiet || chest != w.chest {
		w.mu.Unlock()
		return
	}
	// Drops invalidate hover text even if the page has since changed.
	w.stale = w.stale || input.drop
	press := w.press
	v, ok := screenSlot(w.layout, input.slot)
	current := page == w.page && ok && v < w.size
	w.mu.Unlock()
	if current && press != nil {
		press(p, tx, v)
	}
}
