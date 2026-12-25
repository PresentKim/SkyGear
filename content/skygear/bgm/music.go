// Package bgm switches the looping track for one player in a save.
package bgm

import (
	"math/rand/v2"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
)

// Gate is the loop of the second dimension's hunts.
const Gate = "skygear.iron_horde"

// Islands are the loops of the island. A listener hears one of them a day.
var Islands = []string{
	"skygear.cloudmill",
	"skygear.sailwind_morning",
	"skygear.sky_conveyor",
	"skygear.gear_garden",
}

var (
	playing = core.NewPlayers[string]()
	// playlists holds the shuffled island loops each listener still has to
	// hear, today's first. They go when the listener leaves, so every visit
	// starts with a new shuffle.
	playlists = core.NewPlayers[[]string]()
)

// Current returns the loop selected for this listener, or "" outside a save.
func Current(s *core.Session, p *player.Player) string { return playing.Of(s)[p.H()] }

// Island returns the listener's island loop of today.
func Island(s *core.Session, p *player.Player) string {
	lists := playlists.Of(s)
	if len(lists[p.H()]) == 0 {
		lists[p.H()] = shuffled("")
	}
	return lists[p.H()][0]
}

// NextDay moves the listener on to the next island loop of its shuffle, and to
// a new shuffle after the last. A listener away from the island keeps its loop
// and hears the new one on its return.
func NextDay(s *core.Session, p *player.Player) {
	last := Island(s, p)
	lists := playlists.Of(s)
	if lists[p.H()] = lists[p.H()][1:]; len(lists[p.H()]) == 0 {
		lists[p.H()] = shuffled(last)
	}
	if Current(s, p) == last {
		Set(s, p, Island(s, p))
	}
}

// shuffled returns the island loops in a random order that does not start with
// last, so no loop plays two days in a row.
func shuffled(last string) []string {
	list := make([]string, len(Islands))
	for i, j := range rand.Perm(len(Islands)) {
		list[i] = Islands[j]
	}
	if n := len(list); n > 1 && list[0] == last {
		k := 1 + rand.IntN(n-1)
		list[0], list[k] = list[k], list[0]
	}
	return list
}

// Set leaves the loop on the client until the listener changes areas or the
// day changes. An empty track stops playback on leaving the save.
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
