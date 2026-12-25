package bgm_test

import (
	"slices"
	"testing"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/bgm"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
)

// TestIsland: the save's id and the day decide the island loop. Every loop
// plays once per round, never two days in a row, and saves differ.
func TestIsland(t *testing.T) {
	const days = 200
	seen := map[string]bool{}
	for save := int64(1); save <= 20; save++ {
		a, b := coretest.Session(t), coretest.Session(t)
		a.SaveID, b.SaveID = save, save
		var order []string
		for range days {
			track := bgm.Island(a.Session)
			if other := bgm.Island(b.Session); other != track {
				t.Fatalf("save %d plays %s and %s on the same day", save, track, other)
			}
			if n := len(order); n > 0 && order[n-1] == track {
				t.Fatalf("save %d plays %s two days in a row", save, track)
			}
			order = append(order, track)
			a.Clock.Advance(a.Clock.DayLength())
			b.Clock.Advance(b.Clock.DayLength())
		}
		for round := range slices.Chunk(order, len(bgm.Islands)) {
			for _, track := range bgm.Islands {
				if !slices.Contains(round, track) {
					t.Fatalf("save %d: round %v lacks %s", save, round, track)
				}
			}
		}
		seen[order[0]] = true
	}
	if len(seen) < 2 {
		t.Error("every save starts with the same loop")
	}
}

// TestNextDay: a new day changes the loop for every player on the island, and
// is heard after the hunt by a player at the gate.
func TestNextDay(t *testing.T) {
	s := coretest.Session(t)
	h1, h2 := coretest.SpawnPlayer(s), coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h1, func(p *player.Player, tx *world.Tx) {
		e, _ := h2.Entity(tx)
		hunter := e.(*player.Player)
		before := bgm.Island(s.Session)
		bgm.Set(s.Session, p, before)
		bgm.Set(s.Session, hunter, bgm.Gate)
		s.Clock.Advance(s.Clock.DayLength())
		bgm.NextDay(s.Session, p)
		bgm.NextDay(s.Session, hunter)
		if got := bgm.Current(s.Session, p); got == before || got != bgm.Island(s.Session) {
			t.Errorf("the island plays %s on the new day, want %s", got, bgm.Island(s.Session))
		}
		if got := bgm.Current(s.Session, hunter); got != bgm.Gate {
			t.Errorf("a new day at the gate plays %s", got)
		}
	})
}
