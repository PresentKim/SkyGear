package screens_test

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/event"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/screens"
)

func TestMainMenuHasIcons(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		opts := screens.MainMenu(s.Session, p)
		for _, o := range opts {
			if o.Icon == "" && !strings.HasPrefix(o.Label, ui.HelpToken) {
				t.Errorf("option %q has no icon", o.Label)
			}
		}
	})
}

func TestLostChest(t *testing.T) {
	s := coretest.Session(t).Session
	island.AddLost(s, item.NewStack(item.Apple{}, 100))
	inv := island.LostChest(s, "en").Inventory()
	a, _ := inv.Item(0)
	b, _ := inv.Item(1)
	if inv.Size() != 54 || a.Count() != 64 || b.Count() != 36 {
		t.Fatal("wrong chest size or stack split")
	}
	ctx := event.C(inventory.Holder(nil))
	inv.Handler().HandlePlace(ctx, 2, a)
	if !ctx.Cancelled() {
		t.Fatal("deposit accepted")
	}
	_ = inv.SetItem(0, a.Grow(-7))
	if island.StateOf(s).Lost[0].Count != 93 {
		t.Fatal("partial take")
	}
	_ = inv.SetItem(0, item.Stack{})
	_ = inv.SetItem(1, item.Stack{})
	if len(island.StateOf(s).Lost) != 0 {
		t.Fatal("empty entry retained")
	}
	_ = inv.SetItem(1, b)
	if island.StateOf(s).Lost[0].Count != 36 {
		t.Fatal("rollback lost items")
	}
}

func TestLostChestOverflow(t *testing.T) {
	s := coretest.Session(t).Session
	island.AddLost(s, item.NewStack(item.Apple{}, 54*64+1))
	inv := island.LostChest(s, "en").Inventory()
	_ = inv.SetItem(0, item.Stack{})
	end, _ := island.LostChest(s, "en").Inventory().Item(53)
	if end.Count() != 1 {
		t.Fatal("overflow missing on reopen")
	}
}
