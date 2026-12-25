package bgm_test

import (
	"slices"
	"testing"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/bgm"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
)

// TestNextDay: every island loop plays once per shuffle, never two days in a
// row, and a day that starts at the gate is heard on the return.
func TestNextDay(t *testing.T) {
	s := coretest.Session(t)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, _ *world.Tx) {
		bgm.Set(s.Session, p, bgm.Island(s.Session, p))
		last := ""
		for range 50 {
			var round []string
			for range bgm.Islands {
				now := bgm.Current(s.Session, p)
				if now == last {
					t.Fatalf("%s plays two days in a row", now)
				}
				round, last = append(round, now), now
				bgm.NextDay(s.Session, p)
			}
			for _, track := range bgm.Islands {
				if !slices.Contains(round, track) {
					t.Fatalf("shuffle %v lacks %s", round, track)
				}
			}
		}

		before := bgm.Island(s.Session, p)
		bgm.Set(s.Session, p, bgm.Gate)
		bgm.NextDay(s.Session, p)
		if got := bgm.Current(s.Session, p); got != bgm.Gate {
			t.Errorf("a new day at the gate plays %s", got)
		}
		if bgm.Island(s.Session, p) == before {
			t.Error("the day at the gate did not change the island loop")
		}
	})
}
