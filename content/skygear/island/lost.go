package island

import (
	"fmt"
	"slices"
	"time"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/chestui"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/timed"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/decor"
)

// LostItem is a stack type in the lost-and-found box.
type LostItem struct {
	// Item is the little endian NBT of the item with count 1. Drops are
	// merged when the decoded stacks are Comparable (same item and NBT).
	Item  []byte `json:"item"`
	Count int    `json:"count"`
	// LastDropped is the instance time of the most recent drop.
	LastDropped time.Duration `json:"last_dropped"`
	// stack is Item decoded, once it was needed (decoded).
	stack item.Stack
}

// Decoded is the stack of the entry, with count 1.
func (l *LostItem) Decoded() item.Stack {
	if l.stack.Empty() {
		l.stack = core.DecodeItem(l.Item)
	}
	return l.stack
}

// AddLost merges a stack into the lost-and-found box, most recent first.
func AddLost(s *core.Session, it item.Stack) {
	if it.Empty() || timed.Expired(it) {
		return
	}
	now, _, _ := s.Clock.Now()
	entry := &LostItem{Item: core.EncodeItem(it)}
	for i, l := range StateOf(s).Lost {
		// Compare decoded stacks: encoded NBT bytes are not canonical.
		if l.Decoded().Comparable(it) {
			entry = l
			StateOf(s).Lost = append(StateOf(s).Lost[:i], StateOf(s).Lost[i+1:]...)
			break
		}
	}
	entry.Count += it.Count()
	entry.LastDropped = now
	StateOf(s).Lost = append([]*LostItem{entry}, StateOf(s).Lost...)
	refreshLost(s)
}

// PurgeLost removes entries whose last drop is older than one instance day
// and time-limited items whose time is up.
func PurgeLost(s *core.Session) {
	now, _, _ := s.Clock.Now()
	keep := StateOf(s).Lost[:0]
	for _, l := range StateOf(s).Lost {
		if now-l.LastDropped < s.Clock.DayLength() && !timed.Expired(l.Decoded()) {
			keep = append(keep, l)
		}
	}
	if len(keep) != len(StateOf(s).Lost) {
		StateOf(s).Lost = keep
		refreshLost(s)
	}
}

// All viewers use the same slots. The save keeps merged counts, including
// overflow that becomes visible when the chest is reopened.
var lostWindows = core.NewPart[lostWindow](nil)

type lostWindow struct {
	chest   *chestui.Storage
	lang    string
	entries [54]*LostItem
	minutes [54]int
	filling bool
}

func LostChest(s *core.Session, lang string) *chestui.Storage {
	PurgeLost(s)
	w := lostWindows.Of(s)
	w.lang = lang
	title := "§d§m§l§r" + i18n.T(lang, "lost.title")
	if w.chest == nil {
		w.chest = chestui.NewStorage(2*len(w.entries), title)
		w.chest.Inventory().Handle(lostHandler{s, w})
		w.chest.OnChange(func(slot int, before, after item.Stack) {
			if w.filling || slot >= len(w.entries) {
				return
			}
			l := w.entries[slot]
			if l == nil {
				return
			}
			// A rejected multi-action request restores its previous stacks
			// through SetItem too. Apply both directions of the delta.
			state := StateOf(s)
			if l.Count == 0 && after.Count() > before.Count() {
				state.Lost = append([]*LostItem{l}, state.Lost...)
			}
			l.Count += after.Count() - before.Count()
			if l.Count == 0 {
				state.Lost = slices.DeleteFunc(state.Lost, func(e *LostItem) bool { return e == l })
			}
		})
	}
	w.chest.SetTitle(title)
	w.fill(s)
	return w.chest
}

func refreshLost(s *core.Session) {
	if w := lostWindows.Of(s); w.chest != nil && w.chest.HasViewers() {
		w.fill(s)
	}
}

func (w *lostWindow) fill(s *core.Session) {
	clear(w.entries[:])
	slot := 0
	for _, l := range StateOf(s).Lost {
		if slot == len(w.entries) {
			break
		}
		if l.Count > 0 && !l.Decoded().Empty() {
			w.entries[slot] = l
			slot++
		}
	}
	w.chest.Batch(func() {
		for i := range w.entries {
			w.refreshSlot(s, i)
		}
	})
}

// Use the earlier of the save clock deadline and a timed item's own expiry.
func (l *LostItem) minutesLeft(s *core.Session) int {
	now, _, _ := s.Clock.Now()
	remaining := s.Clock.DayLength() - (now - l.LastDropped)
	if end, ok := timed.Expiry(l.Decoded()); ok {
		remaining = min(remaining, end.Sub(timed.Now()))
	}
	return max(0, int((remaining+time.Minute-1)/time.Minute))
}

// Only refresh the display twin on minute changes. Replacing the real stack
// while a client is taking it would invalidate its stack request.
func (w *lostWindow) tick(s *core.Session) {
	if w.chest == nil || !w.chest.HasViewers() {
		return
	}
	for i, l := range w.entries {
		if l == nil || l.Count <= 0 {
			continue
		}
		n := l.minutesLeft(s)
		if n == 0 {
			PurgeLost(s)
			return
		}
		if w.minutes[i] != n {
			w.show(s, i)
		}
	}
}

func (w *lostWindow) refreshSlot(s *core.Session, slot int) {
	w.filling = true
	defer func() { w.filling = false }()
	var take item.Stack
	if l := w.entries[slot]; l != nil && l.Count > 0 {
		it := l.Decoded()
		take = it.Grow(min(l.Count, it.MaxCount()) - it.Count())
	}
	_ = w.chest.Inventory().SetItem(slot, take)
	w.show(s, slot)
}

func (w *lostWindow) show(s *core.Session, slot int) {
	var show item.Stack
	if l := w.entries[slot]; l != nil && l.Count > 0 {
		it := l.Decoded()
		n := l.minutesLeft(s)
		w.minutes[slot] = n
		expiry := "§e" + fmt.Sprintf(i18n.T(w.lang, "lost.remaining"), n)
		badge := ""
		if n <= 1 {
			expiry = "§c" + i18n.T(w.lang, "lost.soon")
			badge = "§c! §r"
		}
		show = it.Grow(1-it.Count()).WithCustomName(invui.CountMark(ui.CountText(l.Count))+"§r"+badge+i18n.Plain(decor.TipName(w.lang, it))).WithLore(expiry, fmt.Sprintf(i18n.T(w.lang, "lost.tip"), l.Count))
	}
	_ = w.chest.Inventory().SetItem(slot+len(w.entries), show)
}

type lostHandler struct {
	s *core.Session
	w *lostWindow
}

func (h lostHandler) HandlePlace(ctx *inventory.Context, _ int, it item.Stack) {
	if !it.Empty() {
		ctx.Cancel()
	}
}
func (h lostHandler) HandleDrop(ctx *inventory.Context, slot int, it item.Stack) {
	// Shift-click requests as many of this kind as fit. Never spawn an
	// entity. Wait for rollback before touching the shared entry or bag.
	ctx.Cancel()
	p, ok := ctx.Val().(*player.Player)
	if !ok || slot < 0 || slot >= len(h.w.entries) || it.Empty() {
		return
	}
	entry := h.w.entries[slot]
	if entry == nil || !it.Comparable(entry.Decoded()) {
		return
	}
	handle := p.H()
	p.Tx().Defer(func(tx *world.Tx) {
		entity, ok := handle.Entity(tx)
		if !ok {
			return
		}
		p := entity.(*player.Player)
		if h.w.entries[slot] != entry || entry.Count <= 0 || timed.Expired(entry.Decoded()) || !slices.Contains(StateOf(h.s).Lost, entry) {
			return
		}
		stack := entry.Decoded()
		n, err := p.Inventory().AddItem(stack.Grow(entry.Count - stack.Count()))
		if n > 0 {
			entry.Count -= n
			if entry.Count == 0 {
				state := StateOf(h.s)
				state.Lost = slices.DeleteFunc(state.Lost, func(l *LostItem) bool { return l == entry })
				h.w.entries[slot] = nil
			}
			h.w.refreshSlot(h.s, slot)
		}
		if err != nil {
			ui.Notify(p, "%s", i18n.T(i18n.Of(p), "menu.item.inventoryFull"))
		}
	})
}
func (h lostHandler) HandleTake(ctx *inventory.Context, slot int, it item.Stack) {
	if slot < 0 || slot >= len(h.w.entries) {
		ctx.Cancel()
		return
	}
	if it.Empty() {
		return
	}
	l := h.w.entries[slot]
	if l == nil || timed.Expired(it) || l.Count < it.Count() {
		ctx.Cancel()
		return
	}
	if p, ok := ctx.Val().(*player.Player); ok {
		// Refill after the stack request commits or rolls back, so the
		// replacement cannot be taken again in the same request.
		p.Tx().Defer(func(tx *world.Tx) {
			if h.w.entries[slot] != l {
				return
			}
			h.w.refreshSlot(h.s, slot)
		})
	}
}
