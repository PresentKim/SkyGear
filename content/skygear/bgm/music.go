// Package bgm switches the looping track for one player in a save.
package bgm

import (
	"math/rand/v2"
	"slices"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
)

// Gate is the loop of the second dimension's hunts.
const Gate = "skygear.iron_horde"

// Islands are the loops of the island, one a day (Island). At least three are
// needed for shuffle to keep two days in a row apart.
var Islands = []string{
	"skygear.cloudmill",
	"skygear.sailwind_morning",
	"skygear.sky_conveyor",
	"skygear.gear_garden",
}

var playing = core.NewPlayers[string]()

// Current returns the loop selected for this listener, or "" outside a save.
func Current(s *core.Session, p *player.Player) string { return playing.Of(s)[p.H()] }

// Island returns the save's island loop of today. The save's id and the day
// decide it, so every player of the save hears the same loop and a rejoin or a
// restart does not change it.
func Island(s *core.Session) string {
	_, day, _ := s.Clock.Now()
	return islandOn(s.SaveID, day)
}

// islandOn returns the island loop of a save's day (from 1): the days go
// through one shuffle of the loops after another.
func islandOn(save int64, day int) string {
	round, i := (day-1)/len(Islands), (day-1)%len(Islands)
	order := shuffle(save, round)
	// The swap leaves the last loop of a round where it is, so the next round
	// can look it up without knowing about this one's swap.
	if round > 0 && order[0] == shuffle(save, round-1)[len(order)-1] {
		order[0], order[1] = order[1], order[0]
	}
	return Islands[order[i]]
}

// shuffle returns the order of the island loops in a round of a save.
func shuffle(save int64, round int) []int {
	return rand.New(rand.NewPCG(uint64(save), uint64(round))).Perm(len(Islands))
}

// NextDay moves a listener on the island on to today's loop. A listener away
// from the island keeps its loop and hears today's on its return.
func NextDay(s *core.Session, p *player.Player) {
	if slices.Contains(Islands, Current(s, p)) {
		Set(s, p, Island(s))
	}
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
