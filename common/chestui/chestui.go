// Package chestui shows virtual storages as chest windows of any
// size. The windows are backed by an invisible client-only entity
// (window.go, through sghook), and the inventoryui resource pack reads the
// size from a prefix of the window title (like PocketMine's
// CustomSizedInvMenu).
//
// A Storage holds real items that players move in and out. Menus where
// nothing is moved are forms (ui), not chests.
package chestui

import (
	"fmt"
	"sync"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

// MaxRows is the number of rows a window shows before it scrolls.
const MaxRows = 6

// Title returns title with the prefix that makes the inventoryui resource
// pack show a window for size slots: §{rows}§{scroll} followed by nine §r.
func Title(size int, title string) string {
	rows := (size + 8) / 9
	scroll := 0
	if rows > MaxRows {
		rows, scroll = MaxRows, 1
	}
	if rows < 1 {
		rows = 1
	}
	return fmt.Sprintf("§%d§%d§r§r§r§r§r§r§r§r§r%s", rows, scroll, title)
}

// Storage is an inventory shown in chest windows. Changes to its inventory,
// by a viewer or by the server, are shown to every viewer.
type Storage struct {
	inv   *inventory.Inventory
	title string

	mu       sync.Mutex
	viewers  map[viewer]*world.EntityHandle
	onChange func(slot int, before, after item.Stack)
	batching int
	batched  bool
	changes  slotChanges
}

// NewStorage returns an empty storage with size slots. size must be at
// least 1; windows of more than 54 slots scroll.
func NewStorage(size int, title string) *Storage {
	s := &Storage{title: title, viewers: map[viewer]*world.EntityHandle{}}
	s.inv = inventory.New(size, s.slotChanged)
	return s
}

// strictInventories holds the inventories of the storages whose windows close
// on the client's window 255 close (CloseWithClient).
var strictInventories sync.Map

// CloseWithClient makes the windows of s close when the client reports
// closing window 255, which it does when another screen opens over the
// window, or a form opens or closes. Use it for windows never shown with
// forms.
func (s *Storage) CloseWithClient() { strictInventories.Store(s.inv, true) }

// Discard forgets what CloseWithClient and PairItems keep about s, once s is no longer
// used.
func (s *Storage) Discard() {
	strictInventories.Delete(s.inv)
	pairedInventories.Delete(s.inv)
}

// pairedInventories holds the inventories of the storages whose clients see
// two of every single item (PairItems).
var pairedInventories sync.Map

// PairItems makes clients see two of every item s holds one of, whatever it
// stacks to. A press that takes one item off a slot then leaves the slot
// filled while the server has not answered it.
func (s *Storage) PairItems() { pairedInventories.Store(s.inv, true) }

// Inventory returns the inventory of the storage. Its Handler may be set to
// validate moves; its SlotFunc must not be replaced (use OnChange).
func (s *Storage) Inventory() *inventory.Inventory { return s.inv }

// OnChange sets a function called after each slot change.
func (s *Storage) OnChange(f func(slot int, before, after item.Stack)) {
	s.mu.Lock()
	s.onChange = f
	s.mu.Unlock()
}

// SetTitle changes the title used by windows opened afterwards.
func (s *Storage) SetTitle(title string) {
	s.mu.Lock()
	s.title = title
	s.mu.Unlock()
}

// Opening, if set, is called at the start of every Storage.Open, also for a
// player with no client. Tests set it to see which calls open a window.
var Opening func(p *player.Player)

// Open shows the storage to p. onClose, if not nil, is called in p's
// transaction when the window closes for any reason; p and tx are nil if
// the player disconnected. It must run in p's transaction.
func (s *Storage) Open(p *player.Player, onClose func(p *player.Player, tx *world.Tx)) {
	if Opening != nil {
		Opening(p)
	}
	v, h := viewer{clientOf(p)}, p.H()
	if v.cl == nil {
		return
	}
	s.mu.Lock()
	title := s.title
	s.mu.Unlock()
	openWindow(p, s.inv, Title(s.inv.Size(), title), func(p *player.Player, tx *world.Tx) {
		s.mu.Lock()
		delete(s.viewers, v)
		s.mu.Unlock()
		if onClose != nil {
			onClose(p, tx)
		}
	})
	s.mu.Lock()
	s.viewers[v] = h
	s.mu.Unlock()
}

// Viewers returns the handles of the players viewing the storage.
func (s *Storage) Viewers() []*world.EntityHandle {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*world.EntityHandle, 0, len(s.viewers))
	for _, h := range s.viewers {
		out = append(out, h)
	}
	return out
}

// CloseAll closes the windows of every viewer. It may be called from any
// goroutine; each window is closed in its viewer's transaction.
func (s *Storage) CloseAll() {
	for _, h := range s.Viewers() {
		h.Do(func(tx *world.Tx, e world.Entity) {
			Close(e.(*player.Player))
		})
	}
}

// Batch runs f, which changes slots of s, and shows the viewers the result as
// one content update instead of an update a slot: the client redraws its
// window once for it, not once a slot.
func (s *Storage) Batch(f func()) { s.batch(false, f) }

// BatchSlots sends small in-place edits as individual slots. Use Batch for
// a page transition so the client never renders a partially updated page.
func (s *Storage) BatchSlots(f func()) { s.batch(true, f) }

// Limit separate redraws. Overflow selects a single content packet.
type slotChanges struct {
	slots [4]int
	n     int
}

func (c *slotChanges) add(slot int) {
	if c.n > len(c.slots) {
		return
	}
	for _, v := range c.slots[:c.n] {
		if slot == v {
			return
		}
	}
	if c.n < len(c.slots) {
		c.slots[c.n] = slot
	}
	c.n++
}

func (c *slotChanges) delta() []int {
	if c.n > len(c.slots) {
		return nil
	}
	return c.slots[:c.n]
}

func (s *Storage) batch(sparse bool, f func()) {
	s.mu.Lock()
	s.batching++
	s.mu.Unlock()
	f()
	s.mu.Lock()
	s.batching--
	if s.batching != 0 || !s.batched {
		s.mu.Unlock()
		return
	}
	changes := s.changes
	s.batched, s.changes = false, slotChanges{}
	viewers := s.viewerList()
	s.mu.Unlock()
	var slots []int
	if sparse {
		slots = changes.delta()
	}
	for _, v := range viewers {
		v.viewContent(s.inv, slots)
	}
}

func (s *Storage) viewerList() []viewer {
	viewers := make([]viewer, 0, len(s.viewers))
	for v := range s.viewers {
		viewers = append(viewers, v)
	}
	return viewers
}

func (s *Storage) slotChanged(slot int, before, after item.Stack) {
	s.mu.Lock()
	var viewers []viewer
	if s.batching > 0 {
		s.batched = true
		s.changes.add(slot)
	} else {
		viewers = s.viewerList()
	}
	f := s.onChange
	s.mu.Unlock()
	for _, v := range viewers {
		v.viewSlotChange(s.inv, slot, after)
	}
	if f != nil {
		f(slot, before, after)
	}
}
