package machine

import (
	"slices"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/particle"
	"github.com/presentkim/skygear/content/skygear/core"
)

// The automation equipment: the
// electric furnace, the item vacuum and the tree feller. The auto crafter is
// in autocraft.go.

// SmeltOf is what a furnace makes of an item.
func SmeltOf(in item.Stack) (item.Stack, bool) {
	sm, ok := in.Item().(item.Smeltable)
	if !ok {
		return item.Stack{}, false
	}
	p := sm.SmeltInfo().Product
	return p, !p.Empty()
}

// runFurnace smelts the input into the output slot without fuel.
func (st *State) runFurnace() {
	st.process(func(in item.Stack) []item.Stack {
		out, _ := SmeltOf(in)
		return []item.Stack{out}
	}, nil)
}

// The reach of the item vacuum around it: sideways, below and above.
const (
	vacuumReach = 6
	vacuumDown  = 3
	vacuumUp    = 5
)

// runVacuum collects one stack of the dropped items around it every
// interval. A stack that does not fit the output is left lying.
func runVacuum(s *core.Session, st *State, pos cube.Pos, tx *world.Tx) {
	if st.Progress < st.Def.Interval {
		st.TickWork()
		return
	}
	st.Progress = 0
	area := st.vacuumBox(pos)
	// An item counts by its own box, not its position: an item lying on the
	// floor of the area stands exactly on its edge. Only item entities are
	// opened: drawer and plate displays in the area are skipped by type.
	for e := range tx.EntitiesWithinOfType(area.Grow(1), entity.ItemType) {
		ent, ok := e.(*entity.Ent)
		if !ok || !e.H().Type().BBox(e).Translate(e.Position()).IntersectsWith(area) {
			continue
		}
		ib, ok := ent.Behaviour().(*entity.ItemBehaviour)
		if !ok {
			continue
		}
		stack := ib.Item()
		if stack.Empty() || !Fits(st.Inv(), st.Def.Output, []item.Stack{stack}) {
			continue
		}
		put(st.Inv(), st.Def.Output, stack)
		st.Done++
		tx.AddParticle(ent.Position(), particle.EndermanTeleport{})
		_ = ent.Close()
		return
	}
}

// vacuumBox is the area the item vacuum at pos takes items from.
func (st *State) vacuumBox(pos cube.Pos) cube.BBox {
	c, a := st.Centre(KindVacuum, pos), st.Area(KindVacuum)
	x, y, z := float64(c.X()), float64(c.Y()), float64(c.Z())
	ax, az := float64(a.X), float64(a.Z)
	return cube.Box(x-ax, y-float64(a.Down), z-az, x+ax+1, y+float64(a.Up)+1, z+az+1)
}

// The reach of the tree feller: sideways, below and above.
const (
	fellerReach = 5
	fellerDown  = 1
	fellerUp    = 14
	// plantRise is how far above or below the machine the ground it plants on
	// may be.
	plantRise = 1
)

// fellerLocal is what a running save keeps for its tree fellers: the log each
// stuck feller found, by the position of the feller.
type fellerLocal struct{ logAt map[cube.Pos]cube.Pos }

var fellerPart = core.NewPart(func() *fellerLocal { return &fellerLocal{logAt: map[cube.Pos]cube.Pos{}} })

// inFellerReach reports whether at is in the area a around centre.
func inFellerReach(centre, at cube.Pos, a Area) bool {
	d := at.Sub(centre)
	return d[0] >= -a.X && d[0] <= a.X && d[2] >= -a.Z && d[2] <= a.Z && d[1] >= -a.Down && d[1] <= a.Up
}

// logStates covers the primary-layer states of block.Log, including
// stripped logs and all three axes.
var logStates = func() []world.Block {
	var states []world.Block
	for _, wood := range block.WoodTypes() {
		if wood == block.BambooWood() {
			continue
		}
		for axis := cube.Axis(0); axis < 3; axis++ {
			states = append(states, block.Log{Wood: wood, Axis: axis}, block.Log{Wood: wood, Axis: axis, Stripped: true})
		}
	}
	return states
}()

// BlocksWithin reads missing chunks from disk. Use its palette search only
// when the entire horizontal square is already resident. Its upper bound
// is exclusive, so the square includes an extra row on the negative side.
func loadedSquare(tx *world.Tx, c cube.Pos, r int) bool {
	for x := (c.X() - r) >> 4; x <= (c.X()+r-1)>>4; x++ {
		for z := (c.Z() - r) >> 4; z <= (c.Z()+r-1)>>4; z++ {
			if _, ok := tx.BlockLoaded(cube.Pos{x << 4, c.Y(), z << 4}); !ok {
				return false
			}
		}
	}
	return true
}

func highestLog(tx *world.Tx, centre cube.Pos, reach Area) (logAt cube.Pos, found bool) {
	radius := max(reach.X, reach.Z) + 1
	if min(reach.X, reach.Z) >= 4 && loadedSquare(tx, centre, radius) {
		for at := range tx.BlocksWithin(centre, radius, logStates...) {
			if !inFellerReach(centre, at, reach) {
				continue
			}
			if !found || at.Y() > logAt.Y() || at.Y() == logAt.Y() && (at.X() < logAt.X() || at.X() == logAt.X() && at.Z() < logAt.Z()) {
				logAt, found = at, true
			}
		}
		return
	}
	// Scan only the occupied height of each column. Once a log is
	// found, later columns can win only with a strictly higher log.
	// This preserves the original highest-Y, lowest-X, lowest-Z order.
	bottom, top := centre.Y()-reach.Down, centre.Y()+reach.Up

	for x := centre.X() - reach.X; x <= centre.X()+reach.X && bottom <= top; x++ {
		for z := centre.Z() - reach.Z; z <= centre.Z()+reach.Z && bottom <= top; z++ {
			for y := min(top, tx.HighestBlock(x, z)); y >= bottom; y-- {
				at := cube.Pos{x, y, z}
				if _, ok := tx.Block(at).(block.Log); ok {
					logAt, found, bottom = at, true, y+1
					break
				}
			}
		}
	}
	return
}

// runFeller fells the highest log in reach every interval; with no log left
// it plants a sapling from its input.
func runFeller(s *core.Session, st *State, pos cube.Pos, tx *world.Tx) {
	if st.Progress < st.Def.Interval {
		st.TickWork()
		return
	}
	var logAt cube.Pos
	found := false
	reach, centre := st.Area(KindFeller), st.Centre(KindFeller, pos)
	// A feller that is stuck (its output is full) re-checks the log it found
	// instead of scanning the whole area every tick.
	rem := fellerPart.Of(s)
	if at, ok := rem.logAt[pos]; ok {
		if _, isLog := tx.Block(at).(block.Log); isLog && inFellerReach(centre, at, reach) {
			logAt, found = at, true
		} else {
			delete(rem.logAt, pos)
		}
	}
	if !found {
		logAt, found = highestLog(tx, centre, reach)
	}
	st.LastEmptyScan = !found
	if found {
		b := tx.Block(logAt)
		var drops []item.Stack
		if br, ok := b.(block.Breakable); ok && br.BreakInfo().Drops != nil {
			drops = br.BreakInfo().Drops(item.ToolNone{}, nil)
		}
		if !st.RoomFor(drops) {
			rem.logAt[pos] = logAt
			return
		}
		delete(rem.logAt, pos)
		tx.SetBlock(logAt, block.Air{}, nil)
		tx.AddParticle(logAt.Vec3Centre(), particle.BlockBreak{Block: b})
		for _, it := range drops {
			if !it.Empty() {
				st.Emit(it)
			}
		}
		st.Progress = 0
		st.Done++
		return
	}
	st.Progress = 0
	if !st.plantSapling(tx, pos, centre, reach) {
		st.boneMealSapling(tx, centre, reach)
	}
}

// plantSapling plants a sapling from the input of the feller at pos around
// centre, reporting whether it did.
func (st *State) plantSapling(tx *world.Tx, pos, centre cube.Pos, reach Area) bool {
	slot, in, ok := st.FirstInput()
	if !ok {
		return false
	}
	sap, ok := in.Item().(block.Sapling)
	if !ok {
		return false
	}
	at, ok := plantSpot(tx, pos, centre, reach, sap)
	if !ok {
		return false
	}
	tx.SetBlock(at, sap, nil)
	_ = st.Inv().SetItem(slot, in.Grow(-1))
	return true
}

// boneMealSapling uses one bone meal of the feller on the sapling nearest
// centre in reach that it works on, as a player using it would.
func (st *State) boneMealSapling(tx *world.Tx, centre cube.Pos, reach Area) {
	slot := st.Def.Charge[0]
	meal, _ := st.Inv().Item(slot)
	if _, ok := meal.Item().(item.BoneMeal); !ok {
		return
	}
	for _, at := range saplingsNear(tx, centre, reach) {
		if tx.Block(at).(block.Sapling).BoneMeal(at, tx) != item.BoneMealResultNone {
			tx.AddParticle(at.Vec3(), particle.BoneMeal{})
			_ = st.Inv().SetItem(slot, meal.Grow(-1))
			return
		}
	}
}

// saplingsNear are the saplings in reach around centre, nearest first.
func saplingsNear(tx *world.Tx, centre cube.Pos, reach Area) []cube.Pos {
	var out []cube.Pos
	for dx := -reach.X; dx <= reach.X; dx++ {
		for dz := -reach.Z; dz <= reach.Z; dz++ {
			for dy := -plantRise; dy <= plantRise; dy++ {
				at := centre.Add(cube.Pos{dx, dy, dz})
				if _, ok := tx.Block(at).(block.Sapling); ok {
					out = append(out, at)
				}
			}
		}
	}
	horizontal := func(p cube.Pos) int { return (p[0]-centre[0])*(p[0]-centre[0]) + (p[2]-centre[2])*(p[2]-centre[2]) }
	slices.SortStableFunc(out, func(a, b cube.Pos) int { return horizontal(a) - horizontal(b) })
	return out
}

// plantSpot is the place in reach nearest centre where sap grows: on soil,
// free or covered only by grass and the like, and with no sapling or log next
// to it so the trees have room. It is never over or under the feller at pos.
func plantSpot(tx *world.Tx, pos, centre cube.Pos, reach Area, sap block.Sapling) (cube.Pos, bool) {
	var best cube.Pos
	bestDist := -1
	for dx := -reach.X; dx <= reach.X; dx++ {
		for dz := -reach.Z; dz <= reach.Z; dz++ {
			if centre[0]+dx == pos[0] && centre[2]+dz == pos[2] {
				continue
			}
			for dy := -plantRise; dy <= plantRise; dy++ {
				at := centre.Add(cube.Pos{dx, dy, dz})
				if dist := dx*dx + dz*dz; (bestDist < 0 || dist < bestDist) && plantable(tx, at, sap) {
					best, bestDist = at, dist
				}
			}
		}
	}
	return best, bestDist >= 0
}

// plantable reports whether sap can be planted at pos.
func plantable(tx *world.Tx, pos cube.Pos, sap block.Sapling) bool {
	switch b := tx.Block(pos).(type) {
	case block.Air:
	case world.Liquid:
		return false
	case block.Replaceable:
		if !b.ReplaceableBy(sap) {
			return false
		}
	default:
		return false
	}
	if soil, ok := tx.Block(pos.Side(cube.FaceDown)).(block.Soil); !ok || !soil.SoilFor(sap) {
		return false
	}
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			switch tx.Block(pos.Add(cube.Pos{dx, 0, dz})).(type) {
			case block.Sapling, block.Log:
				return false
			}
		}
	}
	return true
}
