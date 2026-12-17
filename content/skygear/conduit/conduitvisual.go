package conduit

import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core"
)

// The conduits of a bundle are its block states (bundlestate.go); the
// connector plates of its item conduit are entities (conduitplate.go).

// showConduit makes sure the bundle at pos shows what it holds now.
func showConduit(s *core.Session, tx *world.Tx, pos cube.Pos, b Bundle) {
	showConduitWith(s, tx, pos, b, plugsOf(tx, pos, b), true)
}

// checkTurn is true once every 20 ticks for a display entity, phased by its
// handle, so owner checks do not all run on the same tick.
func checkTurn(h *world.EntityHandle, current int64) bool {
	return (int64(h.UUID()[0])+current)%20 == 0
}

// showConduitWith is showConduit for a bundle whose plugs are known. Unless
// verify is set, plates whose remembered look is right are taken as alive.
func showConduitWith(s *core.Session, tx *world.Tx, pos cube.Pos, b Bundle, plugs plugs, verify bool) {
	syncPlates(s, tx, pos, b, plugs, verify)
	drawLayers(tx, pos, b)
}

// RemoveVisual removes the plates of the bundle at pos.
func RemoveVisual(s *core.Session, tx *world.Tx, pos cube.Pos) {
	removePlates(s, tx, pos)
}

// RemoveVisuals removes every plate before the world is saved.
func RemoveVisuals(s *core.Session, tx *world.Tx) {
	for pos := range platePositions(LocalOf(s).Plates) {
		removePlates(s, tx, pos)
	}
	clear(LocalOf(s).hidden)
}

// platePositions are the positions of the bundles that have a plate.
func platePositions(plates map[PlateKey]*world.EntityHandle) map[cube.Pos]struct{} {
	out := map[cube.Pos]struct{}{}
	for k := range plates {
		out[k.Pos] = struct{}{}
	}
	return out
}
