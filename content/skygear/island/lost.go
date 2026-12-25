package island

import (
	"slices"
	"time"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/chestui"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/timed"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/progress"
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
	entries [54]*LostItem
	filling bool
}

func LostChest(s *core.Session, lang string) *chestui.Storage {
	PurgeLost(s)
	w := lostWindows.Of(s)
	title := i18n.T(lang, "lost.title")
	if w.chest == nil {
		w.chest = chestui.NewStorage(len(w.entries), title)
		w.chest.Inventory().Handle(lostHandler{s, w})
		w.chest.OnChange(func(slot int, before, after item.Stack) {
			if w.filling {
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
	w.filling = true
	defer func() { w.filling = false }()
	inv := w.chest.Inventory()
	w.chest.Batch(func() {
		clear(w.entries[:])
		slot := 0
		for _, l := range StateOf(s).Lost {
			it := l.Decoded()
			if it.Empty() {
				continue
			}
			for left := l.Count; left > 0; {
				if slot == len(w.entries) {
					return
				}
				n := min(left, it.MaxCount())
				w.entries[slot] = l
				_ = inv.SetItem(slot, it.Grow(n-it.Count()))
				slot++
				left -= n
			}
		}
		for ; slot < len(w.entries); slot++ {
			_ = inv.SetItem(slot, item.Stack{})
		}
	})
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
	h.HandleTake(ctx, slot, it)
}
func (h lostHandler) HandleTake(ctx *inventory.Context, slot int, it item.Stack) {
	if it.Empty() {
		return
	}
	l := h.w.entries[slot]
	if l == nil || timed.Expired(it) || l.Count < it.Count() {
		ctx.Cancel()
		return
	}
	if p, ok := ctx.Val().(*player.Player); ok {
		before := l.Count
		p.H().Do(func(tx *world.Tx, e world.Entity) {
			if tx.World() == h.s.World && l.Count < before {
				progress.Advance(h.s, tx, advancement.Lost)
			}
		})
	}
}
