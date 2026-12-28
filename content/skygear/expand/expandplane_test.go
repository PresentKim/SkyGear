package expand

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/sgitem"
)

func TestExpansionPlanePurchase(t *testing.T) {
	s := coretest.Session(t)
	island.StateOf(s.Session).Chunks = []island.ChunkPos{{0, 0}}
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		Show(s.Session, p)
		defer Stop(s.Session, p, tx)
		e, _ := Of(s.Session, p)
		Step(s.Session, -1, 0)(p, tx)
		plane := expansionPlane(s.Session, p, e)
		if plane.Legend == "" || !strings.Contains(plane.Info, "X -1  Z 0") || !strings.Contains(plane.Summary, "64") || len(plane.Actions) != 2 || plane.Actions[0].Run != nil || plane.Keys[ui.KeyOK] != nil {
			t.Fatalf("short: %+v %s", plane.Actions, plane.Summary)
		}
		if _, err := p.Inventory().AddItem(item.NewStack(sgitem.CompactBlock{Kind: "cobblestone", Level: 1}, 8)); err != nil {
			t.Fatal(err)
		}
		plane = expansionPlane(s.Session, p, e)
		if plane.Actions[0].Run == nil || plane.Keys[ui.KeyOK] == nil {
			t.Fatal("compressed stone not counted")
		}
		plane.Keys[ui.KeyOK](p, tx)
		if !island.Owns(s.Session, e.Target) || len(expansionPlane(s.Session, p, e).Actions) != 1 {
			t.Fatal("purchase did not update the map")
		}
	})
}
