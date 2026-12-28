// Package energy moves RE (RedstoneEnergy) from Sources to Sinks over
// Conduits. A Grid belongs to one world: blocks register as they tick, and
// Step shares out the energy over the networks of recent registrations.
package energy

import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
)

// World is what the grid reads blocks from (*world.Tx).
type World interface {
	Block(pos cube.Pos) world.Block
}

// Source is a block that gives energy.
type Source interface {
	// ExtractEnergy takes up to max RE through face (the face of the block
	// the conduit or neighbour touches) and returns how much it took; with
	// simulate set it only says how much it could give.
	ExtractEnergy(w World, pos cube.Pos, face cube.Face, max int, simulate bool) int
}

// Sink is a block that takes energy.
type Sink interface {
	// ReceiveEnergy puts up to max RE in through face and returns how much it
	// took; with simulate set it only says how much it could take.
	ReceiveEnergy(w World, pos cube.Pos, face cube.Face, max int, simulate bool) int
}

// Ports is optionally implemented by a block whose Source and Sink methods
// are only some of the time meant (a machine type that is a generator or a
// consumer by kind): it says which of the two the block takes part as. A
// block without it takes part in every role it has methods for.
type Ports interface {
	EnergyPorts() (source, sink bool)
}

// RolesOf returns the roles of a block: the Source and the Sink it takes part
// as (nil for the roles it does not).
func RolesOf(b world.Block) (Source, Sink) {
	src, _ := b.(Source)
	snk, _ := b.(Sink)
	if p, ok := b.(Ports); ok {
		isSrc, isSnk := p.EnergyPorts()
		if !isSrc {
			src = nil
		}
		if !isSnk {
			snk = nil
		}
	}
	return src, snk
}

// Conduit is a cable block. EnergyTier is its tier (1 to 3; 0 means the block
// holds no energy conduit).
type Conduit interface {
	EnergyTier() int
}

// Rates are the RE per tick a network of a tier carries; the tier of a
// network is its lowest. They are Ender IO 8.2's energy conduits (energy,
// energetic, vibrant).
var Rates = [...]int{0, 8000, 48000, 192000}

// DirectRate is the RE per tick between touching blocks.
const DirectRate = 160

// RateOf is the rate of a tier (clamped to the known tiers).
func RateOf(tier int) int {
	return Rates[max(1, min(tier, len(Rates)-1))]
}

// Endpoint is a block next to a conduit (or a source): Face is the face of
// that block the conduit touches.
type Endpoint struct {
	Pos  cube.Pos
	Face cube.Face
}

// Network is a set of conduits that touch each other with the blocks that
// give and take energy on them.
type Network struct {
	Conduits []cube.Pos
	Sources  []Endpoint
	Sinks    []Endpoint
	// Rate is the RE per tick the network carries.
	Rate int
}

// IsConduit reports whether b is an energy conduit and of which tier.
func IsConduit(b world.Block) (int, bool) {
	c, ok := b.(Conduit)
	if !ok || c.EnergyTier() <= 0 {
		return 0, false
	}
	return min(c.EnergyTier(), len(Rates)-1), true
}

// Discover finds the network of the conduit at start by walking over the
// conduits that touch it, at most limit of them. Sources and sinks next to
// any of them are collected once each.
func Discover(w World, start cube.Pos, limit int) *Network {
	tier, ok := IsConduit(w.Block(start))
	if !ok {
		return nil
	}
	n := &Network{}
	seen := map[cube.Pos]bool{start: true}
	ends := map[Endpoint]bool{}
	queue := []cube.Pos{start}
	lowest := tier
	for len(queue) > 0 && len(n.Conduits) < limit {
		pos := queue[0]
		queue = queue[1:]
		n.Conduits = append(n.Conduits, pos)
		for _, f := range cube.Faces() {
			next := pos.Side(f)
			b := w.Block(next)
			if t, ok := IsConduit(b); ok {
				lowest = min(lowest, t)
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
				continue
			}
			e := Endpoint{Pos: next, Face: f.Opposite()}
			if ends[e] {
				continue
			}
			ends[e] = true
			src, snk := RolesOf(b)
			if src != nil {
				n.Sources = append(n.Sources, e)
			}
			if snk != nil {
				n.Sinks = append(n.Sinks, e)
			}
		}
	}
	n.Rate = RateOf(lowest)
	return n
}

// Transfer moves up to budget RE from the network's sources to its sinks and
// returns how much moved. Each sink gets its share of what is available, the
// ones that take less leaving more for the others.
func (n *Network) Transfer(w World, budget int) int {
	if budget <= 0 || len(n.Sources) == 0 || len(n.Sinks) == 0 {
		return 0
	}
	var t transfer
	t.resolve(w, n.Sources, n.Sinks, false)
	return t.move(w, budget)
}

// SharedSource exposes a single energy store shared across all faces.
// Its supply must only be counted once even if several cables touch it.
type SharedSource interface {
	Source
	StoredEnergy() int
}

type liveSource struct {
	Endpoint
	src Source
}

type liveSink struct {
	Endpoint
	sink       Sink
	want, give int
}

// transfer belongs to a single step. Only the backing arrays survive it.
type transfer struct {
	sources []liveSource
	sinks   []liveSink
	open    []int
}

func (t *transfer) reset() {
	clear(t.sources)
	clear(t.sinks)
	t.sources = t.sources[:0]
	t.sinks = t.sinks[:0]
}

func (t *transfer) resolve(w World, sources, sinks []Endpoint, sorted bool) {
	var shared map[cube.Pos]bool
	for _, e := range sources {
		src, _ := RolesOf(w.Block(e.Pos))
		if src == nil {
			continue
		}
		if s, ok := src.(SharedSource); ok {
			if s.StoredEnergy() <= 0 {
				continue
			}
			// Grid endpoints are already grouped by position. Discover also
			// serves callers with unordered endpoints.
			if sorted {
				if n := len(t.sources); n > 0 && t.sources[n-1].Pos == e.Pos {
					continue
				}
			} else {
				if shared[e.Pos] {
					continue
				}
				if shared == nil {
					shared = make(map[cube.Pos]bool)
				}
				shared[e.Pos] = true
			}
		}
		t.sources = append(t.sources, liveSource{e, src})
	}
	for _, e := range sinks {
		if _, snk := RolesOf(w.Block(e.Pos)); snk != nil {
			t.sinks = append(t.sinks, liveSink{Endpoint: e, sink: snk})
		}
	}
}

func (t *transfer) move(w World, budget int) int {
	if budget <= 0 || len(t.sinks) == 0 {
		return 0
	}
	supply := 0
	for _, s := range t.sources {
		supply += s.src.ExtractEnergy(w, s.Pos, s.Face, budget-supply, true)
		if supply >= budget {
			break
		}
	}
	moved := t.drain(w, budget, supply)
	left := moved
	for _, s := range t.sources {
		if left <= 0 {
			break
		}
		left -= s.src.ExtractEnergy(w, s.Pos, s.Face, left, false)
	}
	return moved
}

func (t *transfer) drain(w World, budget, supply int) int {
	if supply <= 0 {
		return 0
	}
	demand := 0
	t.open = t.open[:0]
	for i := range t.sinks {
		k := &t.sinks[i]
		k.want = k.sink.ReceiveEnergy(w, k.Pos, k.Face, budget, true)
		k.give = 0
		if k.want > 0 {
			demand += k.want
			t.open = append(t.open, i)
		}
	}
	if demand == 0 {
		return 0
	}
	if demand <= supply {
		for _, i := range t.open {
			t.sinks[i].give = t.sinks[i].want
		}
	} else {
		t.fill(supply)
	}
	moved := 0
	for _, k := range t.sinks {
		if k.give > 0 {
			moved += k.sink.ReceiveEnergy(w, k.Pos, k.Face, k.give, false)
		}
	}
	return moved
}

// fill satisfies the small demands first, then shares the remainder in
// endpoint order. Compact the unfinished indices in place on each pass.
func (t *transfer) fill(left int) {
	open := t.open
	for len(open) > 0 && left > 0 {
		share := left / len(open)
		next := open[:0]
		for _, i := range open {
			k := &t.sinks[i]
			if k.want <= share {
				left -= k.want
				k.give = k.want
			} else {
				next = append(next, i)
			}
		}
		if len(next) == len(open) {
			extra := left % len(open)
			for j, i := range open {
				t.sinks[i].give = share
				if j < extra {
					t.sinks[i].give++
				}
			}
			return
		}
		open = next
	}
}
