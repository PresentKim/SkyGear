package instance

import (
	"time"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/common/ui"
)

const (
	// placeTries is how often a player is put back on its spot while the
	// chunks around it load; placeEvery is the gap between the tries. An
	// instance world loads its chunks in the background when it activates,
	// so the ground under a player entering a save is air for a moment.
	placeTries = 50
	placeEvery = 100 * time.Millisecond
	// placeReleaseTimeout frees the player even if the chunks never load or
	// the client never answers the latency check, so it cannot stay frozen.
	placeReleaseTimeout = placeTries*placeEvery + time.Second
)

// PlaceAt puts p on the nearest safe ground at want (fallback if none) and
// holds it still until the server and client both have the chunks there, as
// a player over unloaded chunks falls through air. Then the loading screen
// (ui.LoadingScreen), if p has one up, closes. Call it in p's transaction.
func PlaceAt(p *player.Player, want, fallback mgl64.Vec3) {
	PlaceThen(p, want, fallback, func(*player.Player, *world.Tx) {})
}

// PlaceThen is PlaceAt that runs then once p is let go and the client has
// taken the last move. A window belongs in then: a move that reaches the
// client with it closes its container and leaves the screen up, empty.
func PlaceThen(p *player.Player, want, fallback mgl64.Vec3, then func(p *player.Player, tx *world.Tx)) {
	p.SetImmobile()
	h, w := p.H(), p.Tx().World()
	released := false
	release := func(p *player.Player, tx *world.Tx) {
		if tx.World() != w || released {
			return
		}
		released = true
		p.Teleport(LandingSpot(tx, p.Position(), fallback))
		p.SetMobile()
		ui.CloseLoading(p)
		sghook.AfterClientSync(p, func(p *player.Player, tx *world.Tx) {
			if tx.World() == w {
				then(p, tx)
			}
		})
	}
	placeAt(h, w, want, fallback, 0, release)
	// Never leave the player frozen: if the ground or the client's answer
	// never arrives, put it on the ground and let it move.
	time.AfterFunc(placeReleaseTimeout, func() {
		h.Do(func(tx *world.Tx, e world.Entity) { release(e.(*player.Player), tx) })
	})
}

// placeAt puts the player at want again after placeEvery until there is
// ground below the spot; then it waits for the client and releases it.
func placeAt(h *world.EntityHandle, w *world.World, want, fallback mgl64.Vec3, n int, release func(p *player.Player, tx *world.Tx)) {
	h.DoAfter(placeEvery, func(tx *world.Tx, e world.Entity) {
		if tx.World() != w {
			return // it changed worlds meanwhile: the move there places it
		}
		p := e.(*player.Player)
		spot := LandingSpot(tx, want, fallback)
		p.Teleport(spot)
		if n < placeTries && !grounded(tx, cube.PosFromVec3(spot)) {
			placeAt(h, w, want, fallback, n+1, release)
			return
		}
		// The client has everything sent so far, the position and chunks
		// included: put it on the ground once more, then let it move.
		sghook.AfterClientSync(p, release)
	})
}
