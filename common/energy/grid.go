package energy

import (
	"slices"
	"sort"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"

	"github.com/presentkim/skygear/common/netgraph"
)

// verifyTicks is the number of ticks that make up the 60 seconds in which
// every network is looked at once.
const verifyTicks = 60 * 20

// BufferOf is the RE one conduit of a tier holds; a network holds the sum.
func BufferOf(tier int) int { return RateOf(tier) / 40 }

// role is what an endpoint block takes part as.
type role struct{ src, snk bool }

// netInfo is what the grid remembers about one network besides its buffer:
// the blocks beside its conduits and its rate. It is edited in place when one
// conduit joins or leaves the network without merging or cutting it, or a
// block beside it changes, and rebuilt only after a merge, a cut or a tier
// change.
type netInfo struct {
	tiers            [4]int
	delivered, ticks int
	ends             map[Endpoint]role
	count            int
	lowest           int // lowest conduit tier
	rate             int
	stale            bool // sources and sinks must be sorted out of ends again
	sources          []Endpoint
	sinks            []Endpoint
}

// Grid shares out the energy of one world. Conduits are put in and taken out
// by events (Place, Remove, Changed); no scan runs on its own.
type Grid struct {
	scratch  transfer
	graph    *netgraph.Graph
	tiers    map[cube.Pos]int
	info     map[netgraph.NetID]*netInfo
	sources  map[cube.Pos]struct{}
	cursor   netgraph.NetID
	credit   int // conduit-ticks earned towards verify
	counters Counters
}

// Counters say how much topology work a grid did since it was made.
type Counters struct {
	// Scans is how many times every network was found again from scratch.
	Scans int64
	// Visited is how many conduits the BFS walks passed over in all.
	Visited int64
}

// Counters returns the topology work done so far.
func (g *Grid) Counters() Counters {
	c := g.counters
	c.Visited = g.graph.Visited()
	return c
}

func NewGrid() *Grid {
	return &Grid{
		graph:   netgraph.New(),
		tiers:   map[cube.Pos]int{},
		info:    map[netgraph.NetID]*netInfo{},
		sources: map[cube.Pos]struct{}{},
	}
}

// Conduits returns how many conduits are in the grid.
func (g *Grid) Conduits() int { return g.graph.Len() }

func faceLinks(p cube.Pos) []cube.Pos {
	out := make([]cube.Pos, 0, 6)
	for _, f := range cube.Faces() {
		out = append(out, p.Side(f))
	}
	return out
}

// Place puts the conduit at pos in the grid with share RE of buffer. If pos is
// already a conduit its tier is read again and the share is added. Nothing
// happens when the block at pos is not a conduit.
func (g *Grid) Place(w World, pos cube.Pos, share int) {
	tier, ok := IsConduit(w.Block(pos))
	if !ok {
		return
	}
	_, known := g.tiers[pos]
	var joins []netgraph.NetID
	for _, q := range faceLinks(pos) {
		if id, ok := g.graph.NetOf(q); ok && !slices.Contains(joins, id) {
			joins = append(joins, id)
		}
	}
	g.tiers[pos] = tier
	id := g.graph.Add(pos, BufferOf(tier), netgraph.Store{Amount: share}, faceLinks)
	ni := g.info[id]
	if known || ni == nil || len(joins) != 1 || joins[0] != id {
		delete(g.info, id)
		return
	}
	// One new conduit joined one known network: edit its info in place.
	ni.count++
	ni.tiers[tier]++
	ni.ticks = 0
	ni.stale = true
	if tier < ni.lowest {
		ni.lowest, ni.rate = tier, RateOf(tier)
	}
	for _, f := range cube.Faces() {
		delete(ni.ends, Endpoint{Pos: pos, Face: f})
	}
	ni.addEnds(w, pos)
}

// Remove takes the conduit at pos out of the grid and returns the buffer that
// went with it.
func (g *Grid) Remove(w World, pos cube.Pos) int {
	id, ok := g.graph.NetOf(pos)
	if !ok {
		return 0
	}
	tier := g.tiers[pos]
	share, parts := g.graph.Remove(pos, faceLinks)
	delete(g.tiers, pos)
	ni := g.info[id]
	if ni == nil || len(parts) != 1 || parts[0] != id {
		delete(g.info, id)
		for _, p := range parts {
			delete(g.info, p)
		}
		return share.Amount
	}
	// The network lost one conduit and was not cut: edit its info in place.
	ni.count--
	ni.tiers[tier]--
	ni.ticks = 0
	ni.stale = true
	for _, f := range cube.Faces() {
		delete(ni.ends, Endpoint{Pos: pos.Side(f), Face: f.Opposite()})
	}
	if b := w.Block(pos); !isConduitBlock(b) {
		if src, snk := RolesOf(b); src != nil || snk != nil {
			for _, f := range cube.Faces() {
				if nid, ok := g.graph.NetOf(pos.Side(f)); ok && nid == id {
					ni.ends[Endpoint{Pos: pos, Face: f}] = role{src != nil, snk != nil}
				}
			}
		}
	}
	if tier == ni.lowest && ni.tiers[tier] == 0 {
		for t, n := range ni.tiers {
			if n > 0 {
				ni.lowest, ni.rate = t, RateOf(t)
				break
			}
		}
	}
	return share.Amount
}

func isConduitBlock(b world.Block) bool {
	_, ok := IsConduit(b)
	return ok
}

// Changed tells the grid that the block at pos changed. A conduit that
// appeared, went or changed tier is placed, removed or reweighed; for any
// other block only the endpoints beside the conduits it touches are read
// again, and no network is walked.
func (g *Grid) Changed(w World, pos cube.Pos) {
	b := w.Block(pos)
	tier, isConduit := IsConduit(b)
	old, known := g.tiers[pos]
	switch {
	case isConduit && !known:
		g.Place(w, pos, 0)
		return
	case isConduit:
		if tier != old {
			g.tiers[pos] = tier
			g.graph.SetWeight(pos, BufferOf(tier))
			if id, ok := g.graph.NetOf(pos); ok {
				delete(g.info, id)
			}
		}
		return
	case known:
		g.Remove(w, pos)
	}
	src, snk := RolesOf(b)
	r := role{src != nil, snk != nil}
	for _, f := range cube.Faces() {
		id, ok := g.graph.NetOf(pos.Side(f))
		if !ok {
			continue
		}
		ni := g.info[id]
		if ni == nil {
			continue // read when the network is first used
		}
		e := Endpoint{Pos: pos, Face: f}
		cur, had := ni.ends[e]
		switch {
		case !r.src && !r.snk:
			if had {
				delete(ni.ends, e)
				ni.stale = true
			}
		case !had || cur != r:
			ni.ends[e] = r
			ni.stale = true
		}
	}
}

// Shares calls yield for every conduit with its part of the buffer of its
// network, for saving.
func (g *Grid) Shares(yield func(pos cube.Pos, share int)) {
	g.graph.Shares(func(pos cube.Pos, s netgraph.Store) { yield(pos, s.Amount) })
}

// Buffer returns the RE held and the RE that fit in the network of the
// conduit at pos.
func (g *Grid) Buffer(pos cube.Pos) (amount, capacity int, ok bool) {
	id, ok := g.graph.NetOf(pos)
	if !ok {
		return 0, 0, false
	}
	return g.graph.Store(id).Amount, g.graph.Capacity(id), true
}

// AddSource registers a source that touches sinks without a conduit (a
// generator next to a machine); a source next to a conduit needs no
// registration.
func (g *Grid) AddSource(pos cube.Pos) { g.sources[pos] = struct{}{} }

// Stats say what a Step found.
type Stats struct {
	Networks, Conduits int
	Moved              int
}

// netInfoOf returns the info of network id, reading the blocks beside its
// conduits if it is not known yet.
func (g *Grid) netInfoOf(w World, id netgraph.NetID) *netInfo {
	if ni := g.info[id]; ni != nil {
		return ni
	}
	ni := &netInfo{ends: map[Endpoint]role{}, stale: true}
	g.graph.Each(id, func(pos cube.Pos) { // ends is a set and sorted later
		ni.count++
		ni.tiers[g.tiers[pos]]++
		if t := g.tiers[pos]; ni.lowest == 0 || t < ni.lowest {
			ni.lowest = t
		}
		ni.addEnds(w, pos)
	})
	ni.rate = RateOf(ni.lowest)
	g.info[id] = ni
	return ni
}

// addEnds puts the sources and sinks beside the conduit at pos in ends.
func (ni *netInfo) addEnds(w World, pos cube.Pos) {
	for _, f := range cube.Faces() {
		next := pos.Side(f)
		b := w.Block(next)
		if isConduitBlock(b) {
			continue
		}
		src, snk := RolesOf(b)
		if src != nil || snk != nil {
			ni.ends[Endpoint{Pos: next, Face: f.Opposite()}] = role{src != nil, snk != nil}
			ni.stale = true
		}
	}
}

func (ni *netInfo) sort() {
	if !ni.stale {
		return
	}
	ni.stale = false
	ni.sources, ni.sinks = ni.sources[:0], ni.sinks[:0]
	for e, r := range ni.ends {
		if r.src {
			ni.sources = append(ni.sources, e)
		}
		if r.snk {
			ni.sinks = append(ni.sinks, e)
		}
	}
	less := func(s []Endpoint) func(i, j int) bool {
		return func(i, j int) bool {
			if s[i].Pos != s[j].Pos {
				return s[i].Pos[0] < s[j].Pos[0] || (s[i].Pos[0] == s[j].Pos[0] && (s[i].Pos[1] < s[j].Pos[1] || (s[i].Pos[1] == s[j].Pos[1] && s[i].Pos[2] < s[j].Pos[2])))
			}
			return s[i].Face < s[j].Face
		}
	}
	sort.Slice(ni.sources, less(ni.sources))
	sort.Slice(ni.sinks, less(ni.sinks))
}

// Reading describes the last completed grid step, excluding buffer charging
// and direct neighbour transfers. Mixed grids share the lowest tier rate.
type Reading struct {
	Delivered               float64
	Limit, Lowest, Limiting int
}

// ReadingAt never scans topology from a tooltip.
func (g *Grid) ReadingAt(pos cube.Pos) (Reading, bool) {
	id, ok := g.graph.NetOf(pos)
	n := g.info[id]
	if !ok || n == nil || n.stale || n.ticks <= 0 {
		return Reading{}, false
	}
	r := Reading{Delivered: float64(n.delivered) / float64(n.ticks), Limit: n.rate, Lowest: n.lowest}
	if count := n.tiers[n.lowest]; count < n.count {
		r.Limiting = count
	}
	return r, true
}

// Step moves the energy of ticks ticks. A network carries up to its rate ×
// ticks into its sinks and up to the same out of its sources. Sources feed
// sinks first; what the sinks did not take fills the buffer, and what the
// sinks still want comes from the buffer. Every registered direct source
// gives the sinks it touches up to DirectRate × ticks. At the end the networks
// the verify credit pays for are checked against the world.
func (g *Grid) Step(w World, ticks int) Stats {
	var st Stats
	ids := g.graph.Nets()
	for id := range g.info {
		if g.graph.Size(id) == 0 {
			delete(g.info, id)
		}
	}
	for _, id := range ids {
		ni := g.netInfoOf(w, id)
		st.Networks++
		st.Conduits += ni.count
		ni.delivered, ni.ticks = g.flow(w, id, ni, ni.rate*ticks), ticks
		st.Moved += ni.delivered
	}
	for pos := range g.sources {
		src, _ := RolesOf(w.Block(pos))
		if src == nil {
			delete(g.sources, pos)
			continue
		}
		left := DirectRate * ticks
		if s, ok := src.(SharedSource); ok {
			left = min(left, s.StoredEnergy())
		}
		for _, f := range cube.Faces() {
			if left <= 0 {
				break
			}
			next := pos.Side(f)
			b := w.Block(next)
			if isConduitBlock(b) {
				continue
			}
			_, sink := RolesOf(b)
			if sink == nil {
				continue
			}
			offered := src.ExtractEnergy(w, pos, f, left, true)
			if offered <= 0 {
				continue
			}
			got := sink.ReceiveEnergy(w, next, f.Opposite(), offered, false)
			if got > 0 {
				src.ExtractEnergy(w, pos, f, got, false)
				st.Moved += got
				left -= got
			}
		}
	}
	g.verify(w, ticks, ids)
	return st
}

// flow runs one network for a Step with limit RE of throughput each way and
// returns what reached the sinks.
func (g *Grid) flow(w World, id netgraph.NetID, ni *netInfo, limit int) int {
	ni.sort()
	t := &g.scratch
	t.resolve(w, ni.sources, ni.sinks, true)
	defer t.reset()
	store := g.graph.Store(id).Amount
	capacity := g.graph.Capacity(id)
	direct := t.move(w, limit)
	moved := direct
	// What the sinks left of the supply fills the buffer.
	want := min(limit-direct, capacity-store)
	for _, s := range t.sources {
		if want <= 0 {
			break
		}
		got := s.src.ExtractEnergy(w, s.Pos, s.Face, want, false)
		store += got
		want -= got
	}
	// What the sinks still want comes from the buffer.
	if budget := min(limit-direct, store); budget > 0 && len(t.sinks) > 0 {
		out := t.drain(w, budget, budget)
		store -= out
		moved += out
	}
	g.graph.SetStore(id, netgraph.Store{Amount: store})
	return moved
}

// verify checks networks against the world, going round so that all of them
// are seen about once in a minute. Every Step earns conduits × ticks of
// credit; checking a network costs its conduits × verifyTicks, so a whole
// round costs one minute of Steps. A network is only checked once the credit
// pays for all of it, so a Step on unchanged networks usually walks nothing.
func (g *Grid) verify(w World, ticks int, ids []netgraph.NetID) {
	conduits := g.graph.Len()
	if conduits == 0 {
		g.credit = 0
		return
	}
	g.credit = min(g.credit+conduits*max(1, ticks), conduits*verifyTicks)
	start := sort.Search(len(ids), func(i int) bool { return ids[i] > g.cursor })
	isNode := func(p cube.Pos) (int, bool) {
		tier, ok := IsConduit(w.Block(p))
		if !ok {
			delete(g.tiers, p)
			return 0, false
		}
		g.tiers[p] = tier
		return BufferOf(tier), true
	}
	for k := 0; k < len(ids); k++ {
		id := ids[(start+k)%len(ids)]
		cost := g.graph.Size(id) * verifyTicks
		if g.credit < cost {
			return
		}
		g.credit -= cost
		g.cursor = id
		if g.graph.VerifyFixedLinks(id, faceLinks, isNode) {
			delete(g.info, id)
		}
	}
}
