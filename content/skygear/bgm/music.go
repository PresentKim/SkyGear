// Package bgm switches the looping track for one player in a save.
package bgm

import (
	"github.com/df-mc/dragonfly/server/player"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
)

const (
	Island = "skygear.cloudmill"
	Gate   = "skygear.iron_horde"
)

var playing = core.NewPlayers[string]()

// Current returns the loop selected for this listener, or "" outside a save.
func Current(s *core.Session, p *player.Player) string { return playing.Of(s)[p.H()] }

// Set leaves the loop on the client until the listener changes areas.
// An empty track stops playback on leaving the save.
func Set(s *core.Session, p *player.Player, track string) {
	tracks := playing.Of(s)
	prev := tracks[p.H()]
	if prev == track {
		return
	}
	if prev != "" {
		sghook.StopLocalSound(p, prev)
	}
	if track != "" {
		sghook.PlayLocalSound(p, track, true)
	}
	tracks[p.H()] = track
}
