package invui

import (
	"slices"
	"strings"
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

	mu      sync.Mutex
	open    bool
	quiet   bool
	layouts []string
	// A page can change without reopening the chest.
	page   uint64
	layout string
	size   int
	press  func(p *player.Player, tx *world.Tx, slot int)
	closed func(p *player.Player, tx *world.Tx)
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
	key := ""
	if len(items) > SlotKey {
		key = items[SlotKey].CustomName()
	}
	layout := LayoutOf(key)
	w := windowOf(p)
	w.mu.Lock()
	open := w.open
	moved := open && !slices.Contains(w.layouts, layout)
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
		w.layouts = windowLayouts(key)
	}
	layouts := w.layouts
	w.mu.Unlock()
	w.refresh(layout, items)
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

// A lobby can open on the welcome guide before the home screen. Build
// the shared controls immediately so Back can keep the same chest.
func windowLayouts(key string) []string {
	layout := LayoutOf(key)
	if strings.HasSuffix(key, KeyLobby) && slices.Contains(Shared[KeyHome], layout) {
		return LayoutsFor(KeyHome)
	}
	return LayoutsFor(layout)
}

func (w *window) show(p *player.Player, layouts []string) {
	w.mu.Lock()
	w.open, w.quiet = true, false
	w.mu.Unlock()
	w.st.SetTitle(Title(layouts))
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

func same(a, b item.Stack) bool {
	if a.Empty() || b.Empty() {
		return a.Empty() == b.Empty()
	}
	return a.Comparable(b) && a.Count() == b.Count() && a.CustomName() == b.CustomName()
}

// Menu items never move. Only a drop from this inventory is a press.
type handler struct{ w *window }

func (h handler) HandleTake(ctx *inventory.Context, _ int, _ item.Stack)  { ctx.Cancel() }
func (h handler) HandlePlace(ctx *inventory.Context, _ int, _ item.Stack) { ctx.Cancel() }

func (h handler) HandleDrop(ctx *inventory.Context, slot int, _ item.Stack) {
	ctx.Cancel()
	p, ok := ctx.Val().(*player.Player)
	if !ok {
		return
	}
	// Capture the page before scheduling so a queued press cannot activate
	// the same slot on a replacement page (including a reopened window).
	w := h.w
	w.mu.Lock()
	page := w.page
	w.mu.Unlock()
	p.H().Do(func(tx *world.Tx, e world.Entity) {
		w.dispatch(e.(*player.Player), tx, page, slot)
	})
}

func (w *window) dispatch(p *player.Player, tx *world.Tx, page uint64, slot int) {
	w.mu.Lock()
	press := w.press
	v, ok := screenSlot(w.layout, slot)
	current := w.open && !w.quiet && page == w.page && ok && v < w.size
	w.mu.Unlock()
	if current && press != nil {
		press(p, tx, v)
	}
}
