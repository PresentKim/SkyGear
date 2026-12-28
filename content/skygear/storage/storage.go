package storage

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/sound"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/textsearch"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/textfmt"
)

// The drawer controller (after Storage Drawers'): it makes the drawers that
// touch it, directly or through each other, the drawer trims (blocks that
// only connect) and the drawer interfaces, up to controllerReach blocks
// away, one storage: hoppers and conduits put items into it and take them
// out through the controller, a click deposits the held stack and a second
// click the inventory. A drawer interface in the set does what the
// controller does. A set holds one controller: when two touch it, neither
// works.

// controllerReach is how far (in blocks, each axis) from the controller a block
// still belongs to its network.
const controllerReach = 16

type storageDrawer struct {
	Pos cube.Pos
	D   Drawer
}

// network is what a controller reaches: its drawers, nearest first, and
// its drawer interfaces.
type network struct {
	drawers []cube.Pos
	ifaces  []cube.Pos
}

// Network finds the drawers of the controller at pos, or of the controller
// of the drawer interface at pos.
func Network(tx *world.Tx, pos cube.Pos) []storageDrawer {
	var out []storageDrawer
	for sd := range liveDrawers(tx, pos) {
		out = append(out, sd)
	}
	return out
}

// liveDrawers shares only topology. Read each value just before use, so a
// partial transfer never copies the whole network or reuses an old count.
func liveDrawers(tx *world.Tx, pos cube.Pos) func(func(storageDrawer) bool) {
	return func(yield func(storageDrawer) bool) {
		if isInterface(tx.Block(pos)) {
			ctl, ok := interfaceController(tx, pos)
			if !ok {
				return
			}
			pos = ctl
		}
		ps := controllerNetwork(tx, pos).drawers
		for i, p := range ps {
			d, ok := tx.Block(p).(Drawer)
			if !ok {
				// Raw world edits can bypass placement hooks. Recheck connectivity
				// without replaying any transfers already made by the caller.
				if s := core.At(tx); s != nil {
					invalidateNetworks(s)
				}
				seen := map[cube.Pos]bool{}
				for _, prev := range ps[:i] {
					seen[prev] = true
				}
				for _, q := range controllerNetwork(tx, pos).drawers {
					if !seen[q] {
						if v, ok := tx.Block(q).(Drawer); ok && !yield(storageDrawer{q, v}) {
							return
						}
					}
				}
				return
			}
			if !yield(storageDrawer{p, d}) {
				return
			}
		}
	}
}

func controllerNetwork(tx *world.Tx, pos cube.Pos) network {
	s := core.At(tx)
	if s == nil {
		return findNetwork(tx, pos)
	}
	l := LocalOf(s)
	now := networkTick()
	if c, ok := l.networks[pos]; ok && c.tick == now {
		return c.network
	}
	n := findNetwork(tx, pos)
	if l.networks == nil {
		l.networks = map[cube.Pos]networkCache{}
	}
	l.networks[pos] = networkCache{now, n}
	return n
}

type networkCache struct {
	tick int64
	network
}

// interfaceCache is the controller of a drawer interface found at a tick.
type interfaceCache struct {
	tick int64
	ctl  cube.Pos
	ok   bool
}

// networkTick is the tick (50 ms step) the network lists are kept for.
var networkTick = func() int64 { return time.Now().UnixMilli() / 50 }

// invalidateNetworks forgets the cached network lists (a drawer, trim,
// interface or controller was placed or broken).
func invalidateNetworks(s *core.Session) {
	clear(LocalOf(s).networks)
	clear(LocalOf(s).interfaces)
}

// InvalidateNetworks is invalidateNetworks for a machine of a drawer set
// placed or broken.
func InvalidateNetworks(s *core.Session) { invalidateNetworks(s) }

// IsSetMachine reports whether kind is a machine of a drawer set: the
// controller, the trim or the interface.
func IsSetMachine(kind string) bool {
	return kind == machine.KindDrawerController || kind == machine.KindDrawerTrim || kind == machine.KindDrawerInterface
}

func findNetwork(tx *world.Tx, pos cube.Pos) network {
	seen := map[cube.Pos]bool{pos: true}
	queue := []cube.Pos{pos}
	var n network
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, f := range cube.Faces() {
			next := at.Side(f)
			if seen[next] || !within(next, pos, controllerReach) {
				continue
			}
			seen[next] = true
			switch b := tx.Block(next).(type) {
			case Drawer:
				n.drawers = append(n.drawers, next)
				queue = append(queue, next)
			case machine.Machine:
				switch b.Kind {
				case machine.KindDrawerController:
					return network{}
				case machine.KindDrawerTrim, machine.KindDrawerInterface:
					queue = append(queue, next)
					if b.Kind == machine.KindDrawerInterface {
						n.ifaces = append(n.ifaces, next)
					}
				}
			}
		}
	}
	sort.SliceStable(n.drawers, func(i, j int) bool { return distSq(n.drawers[i], pos) < distSq(n.drawers[j], pos) })
	return n
}

func within(a, b cube.Pos, reach int) bool {
	return core.Abs(a.X()-b.X()) <= reach && core.Abs(a.Y()-b.Y()) <= reach && core.Abs(a.Z()-b.Z()) <= reach
}

func isInterface(b world.Block) bool {
	m, ok := b.(machine.Machine)
	return ok && m.Kind == machine.KindDrawerInterface
}

// interfaceController finds the controller whose network holds the drawer
// interface at pos.
func interfaceController(tx *world.Tx, pos cube.Pos) (cube.Pos, bool) {
	s := core.At(tx)
	if s == nil {
		return findInterfaceController(tx, pos)
	}
	l := LocalOf(s)
	now := networkTick()
	if c, ok := l.interfaces[pos]; ok && c.tick == now {
		return c.ctl, c.ok
	}
	ctl, ok := findInterfaceController(tx, pos)
	if l.interfaces == nil {
		l.interfaces = map[cube.Pos]interfaceCache{}
	}
	l.interfaces[pos] = interfaceCache{now, ctl, ok}
	return ctl, ok
}

// findInterfaceController walks the set from the interface at pos to the
// controllers it touches, as far as a controller could reach past it, and
// returns the one whose network holds the interface.
func findInterfaceController(tx *world.Tx, pos cube.Pos) (cube.Pos, bool) {
	seen := map[cube.Pos]bool{pos: true}
	queue := []cube.Pos{pos}
	var ctls []cube.Pos
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, f := range cube.Faces() {
			next := at.Side(f)
			if seen[next] || !within(next, pos, 2*controllerReach) {
				continue
			}
			seen[next] = true
			switch b := tx.Block(next).(type) {
			case Drawer:
				queue = append(queue, next)
			case machine.Machine:
				if b.Kind == machine.KindDrawerController {
					ctls = append(ctls, next)
				} else if b.Kind == machine.KindDrawerTrim || b.Kind == machine.KindDrawerInterface {
					queue = append(queue, next)
				}
			}
		}
	}
	for _, c := range ctls {
		if within(c, pos, controllerReach) && slices.Contains(controllerNetwork(tx, c).ifaces, pos) {
			return c, true
		}
	}
	return cube.Pos{}, false
}

func distSq(a, b cube.Pos) int {
	dx, dy, dz := a.X()-b.X(), a.Y()-b.Y(), a.Z()-b.Z()
	return dx*dx + dy*dy + dz*dz
}

// storeDrawer saves a changed drawer.
func storeDrawer(tx *world.Tx, pos cube.Pos, d Drawer) {
	if s := core.At(tx); s != nil {
		SetDrawer(s, tx, pos, d)
	} else {
		tx.SetBlockEntity(pos, d)
	}
}

// ControllerInsert puts st into the network: first into drawers that already hold
// that item, then into empty ones that take it; it returns how many it took.
func ControllerInsert(tx *world.Tx, pos cube.Pos, st item.Stack) int {
	return controllerInsertPasses(tx, pos, st, 2)
}

// ControllerInsertHeld is controllerInsert into the drawers that already hold
// the kind of item only: it never fills an empty drawer with a new kind.
func ControllerInsertHeld(tx *world.Tx, pos cube.Pos, st item.Stack) int {
	return controllerInsertPasses(tx, pos, st, 1)
}

func controllerInsertPasses(tx *world.Tx, pos cube.Pos, st item.Stack, passes int) int {
	taken := 0
	var empty []cube.Pos
	insert := func(p cube.Pos, d Drawer) {
		if n := d.Insert(st, st.Count()-taken); n > 0 {
			taken += n
			storeDrawer(tx, p, d)
		}
	}
	for sd := range liveDrawers(tx, pos) {
		if sd.D.Item.Empty() {
			if passes > 1 && !sd.D.Locked {
				empty = append(empty, sd.Pos)
			}
			continue
		}
		insert(sd.Pos, sd.D)
		if taken >= st.Count() {
			return taken
		}
	}
	for _, p := range empty {
		if d, ok := tx.Block(p).(Drawer); ok && d.Item.Empty() && !d.Locked {
			insert(p, d)
		}
		if taken >= st.Count() {
			break
		}
	}
	return taken
}

// ControllerPeek returns the first stack in the network that want accepts.
func ControllerPeek(tx *world.Tx, pos cube.Pos, want func(item.Stack) bool) item.Stack {
	for sd := range liveDrawers(tx, pos) {
		if sd.D.Count > 0 && (want == nil || want(sd.D.Item)) {
			return sd.D.Item.Grow(int(min(sd.D.Count, int64(sd.D.Item.MaxCount()))) - sd.D.Item.Count())
		}
	}
	return item.Stack{}
}

// ControllerExtract takes up to n items of the kind of st out of the network.
func ControllerExtract(tx *world.Tx, pos cube.Pos, st item.Stack, n int) item.Stack {
	var out item.Stack
	got := 0
	for sd := range liveDrawers(tx, pos) {
		if got >= n {
			break
		}
		if sd.D.Count == 0 || !sd.D.Item.Comparable(st) {
			continue
		}
		d := sd.D
		part := d.Extract(min(n-got, int(d.Count)))
		if part.Empty() {
			continue
		}
		storeDrawer(tx, sd.Pos, d)
		got += part.Count()
		out = part.Grow(got - part.Count())
	}
	return out
}

// Entry is an item the network holds with its count.
type Entry struct {
	Item  item.Stack
	Count int64
}

// RangeContents visits non-empty drawers without merging or sorting them.
// Returning false stops the scan. The result counts visited drawers.
func RangeContents(tx *world.Tx, pos cube.Pos, yield func(item.Stack, int64) bool) int {
	drawers := 0
	for sd := range liveDrawers(tx, pos) {
		drawers++
		if sd.D.Count > 0 && !yield(sd.D.Item, sd.D.Count) {
			break
		}
	}
	return drawers
}

func Contents(tx *world.Tx, pos cube.Pos) ([]Entry, int) {
	// Narrow comparisons by identity, but always check Comparable for
	// collisions (e.g. different tag types with the same printed value).
	type bucket struct {
		name, custom, data string
		meta               int16
	}
	index := map[bucket][]int{}
	var list []Entry
	drawers := RangeContents(tx, pos, func(st item.Stack, count int64) bool {
		name, meta := st.Item().EncodeItem()
		key := bucket{name: name, meta: meta, custom: st.CustomName()}
		if data := st.Values(); len(data) > 0 {
			key.data = fmt.Sprint(data)
		}
		for _, i := range index[key] {
			if list[i].Item.Comparable(st) {
				list[i].Count += count
				return true
			}
		}
		index[key] = append(index[key], len(list))
		list = append(list, Entry{st, count})
		return true
	})
	sort.SliceStable(list, func(i, j int) bool { return list[i].Count > list[j].Count })
	return list, drawers
}

// Lines are the WAILA lines of a controller or drawer interface.
func Lines(lang string, tx *world.Tx, pos cube.Pos) []string {
	list, drawers := Contents(tx, pos)
	var total int64
	for _, e := range list {
		total += e.Count
	}
	return []string{fmt.Sprintf(i18n.T(lang, "storage.lines"), drawers, len(list), total)}
}

// IsDrawerController reports whether b is a drawer controller or a drawer
// interface, the blocks that stand for a drawer set.
func IsDrawerController(b world.Block) bool {
	m, ok := b.(machine.Machine)
	return ok && (m.Kind == machine.KindDrawerController || m.Kind == machine.KindDrawerInterface)
}

// UseController handles a click on a controller or drawer interface: it
// deposits the held stack (all of it), and a second click within 500ms of
// a click also deposits the inventory (depositAll).
func UseController(s *core.Session, p *player.Player, tx *world.Tx, pos cube.Pos) {
	last := lastUse.Of(s)[p.H()]
	double := last.Pos == pos && time.Since(last.at) < 500*time.Millisecond
	lastUse.Of(s)[p.H()] = drawerUse{Pos: pos, at: time.Now()}
	held, off := p.HeldItems()
	total := 0
	if n := ControllerInsert(tx, pos, held); n > 0 {
		p.SetHeldItems(held.Grow(-n), off)
		total += n
	}
	if double {
		total += depositAll(tx, pos, p)
	}
	if total > 0 {
		tx.PlaySound(pos.Vec3Centre(), sound.ItemAdd{})
	}
}

// depositAll puts everything of p's inventory that the network already holds
// a kind of into it, and returns how many items went in.
func depositAll(tx *world.Tx, pos cube.Pos, p *player.Player) int {
	inv := p.Inventory()
	total := 0
	for slot, st := range inv.Slots() {
		if st.Empty() {
			continue
		}
		if n := ControllerInsertHeld(tx, pos, st); n > 0 {
			_ = inv.SetItem(slot, st.Grow(-n))
			total += n
		}
	}
	return total
}

// Filter keeps the entries whose name matches query.
func Filter(lang string, list []Entry, query string) []Entry {
	if query == "" {
		return list
	}
	var out []Entry
	for _, e := range list {
		if Matches(lang, e.Item, query) {
			out = append(out, e)
		}
	}
	return out
}

// Matches reports whether the item passes the storage search.
func Matches(lang string, st item.Stack, query string) bool {
	return query == "" || textsearch.Match(query, naming.ItemName(lang, st))
}

// storageOrder is how a storage list is sorted; the zero value is the most
// items first.
type storageOrder int

const (
	OrderCountDesc storageOrder = iota
	OrderCountAsc
	OrderNameAsc
	OrderNameDesc
)

// Sort returns list sorted by o, names in lang.
func Sort(lang string, list []Entry, o storageOrder) []Entry {
	sorted := make([]Entry, len(list))
	for i, j := range SortIndices(lang, list, o) {
		sorted[i] = list[j]
	}
	return sorted
}

// SortIndices keeps associated data (such as network keys) in the same
// stable order without re-encoding items or moving stacks during sorting.
func SortIndices(lang string, list []Entry, o storageOrder) []int {
	order := make([]int, len(list))
	for i := range order {
		order[i] = i
	}
	var names []string
	if o == OrderNameAsc || o == OrderNameDesc {
		names = make([]string, len(list))
		for i, e := range list {
			names[i] = textfmt.PlainName(naming.ItemName(lang, e.Item))
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch o {
		case OrderCountAsc:
			return cmp.Compare(list[a].Count, list[b].Count)
		case OrderNameAsc:
			return strings.Compare(names[a], names[b])
		case OrderNameDesc:
			return strings.Compare(names[b], names[a])
		}
		return cmp.Compare(list[b].Count, list[a].Count)
	})
	return order
}
