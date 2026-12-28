package screens_test

import (
	"strings"
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/event"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/timed"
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
	b, _ := inv.Item(54)
	if inv.Size() != 108 || a.Count() != 64 || !strings.HasPrefix(b.CustomName(), invui.CountMark("100")) {
		t.Fatal("wrong chest size, take stack or total")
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
	ctx = event.C(inventory.Holder(nil))
	inv.Handler().HandleTake(ctx, 54, b)
	if !ctx.Cancelled() {
		t.Fatal("display stack can be taken")
	}
	_ = inv.SetItem(0, a)
	_ = inv.SetItem(0, item.Stack{})
	left, _ := island.LostChest(s, "en").Inventory().Item(0)
	if left.Count() != 36 {
		t.Fatal("remaining stack")
	}
	_ = inv.SetItem(0, item.Stack{})
	if len(island.StateOf(s).Lost) != 0 {
		t.Fatal("empty entry retained")
	}
	_ = inv.SetItem(0, left)
	if island.StateOf(s).Lost[0].Count != 36 {
		t.Fatal("rollback lost items")
	}
}

func TestLostChestOverflow(t *testing.T) {
	s := coretest.Session(t).Session
	for i := 0; i < 55; i++ {
		island.AddLost(s, item.NewStack(item.Apple{}, 1).WithValue("id", i))
	}
	inv := island.LostChest(s, "en").Inventory()
	_ = inv.SetItem(0, item.Stack{})
	end, _ := island.LostChest(s, "en").Inventory().Item(53)
	if end.Count() != 1 {
		t.Fatal("overflow missing on reopen")
	}
}

func TestLostRefillAfterTransaction(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	island.AddLost(s.Session, item.NewStack(item.Apple{}, 150))
	inv := island.LostChest(s.Session, "en").Inventory()
	for _, want := range []int{86, 22, 0} {
		coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
			a, _ := inv.Item(0)
			ctx := event.C(inventory.Holder(p))
			inv.Handler().HandleTake(ctx, 0, a)
			if ctx.Cancelled() {
				t.Fatal("take rejected")
			}
			_ = inv.SetItem(0, item.Stack{})
		})
		a, _ := inv.Item(0)
		b, _ := inv.Item(54)
		if a.Count() != min(want, 64) || (want == 0 && !b.Empty()) || (want > 0 && !strings.HasPrefix(b.CustomName(), invui.CountMark(ui.CountText(want)))) {
			t.Fatalf("after take: %d, %q, want total %d", a.Count(), b.CustomName(), want)
		}
	}
}

func TestRecoverLostKind(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	apple := item.NewStack(item.Apple{}, 1).WithValue("variant", 1)
	island.AddLost(s.Session, apple.Grow(149))
	inv := island.LostChest(s.Session, "en").Inventory()
	recoverKind := func() {
		coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
			ctx := event.C(inventory.Holder(p))
			inv.Handler().HandleDrop(ctx, 0, apple)
			if !ctx.Cancelled() {
				t.Fatal("recovery must not drop an entity")
			}
		})
	}
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		for i := range p.Inventory().Size() {
			_ = p.Inventory().SetItem(i, item.NewStack(item.Apple{}, 64))
		}
		_ = p.Inventory().SetItem(0, apple.Grow(60))
		_ = p.Inventory().SetItem(1, item.Stack{})
	})
	recoverKind()
	recoverKind() // Full bag cannot consume the remaining entry.
	left, _ := inv.Item(54)
	if entries := island.StateOf(s.Session).Lost; len(entries) != 1 || entries[0].Count != 83 || !strings.HasPrefix(left.CustomName(), invui.CountMark("83")) {
		t.Fatal("partial recovery did not preserve the remaining total")
	}
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		for i := range 2 {
			if it, _ := p.Inventory().Item(i); !it.Equal(apple.Grow(63)) {
				t.Fatalf("slot %d: lost count or metadata", i)
			}
			_ = p.Inventory().SetItem(i, item.Stack{})
		}
	})
	recoverKind()
	if len(island.StateOf(s.Session).Lost) != 0 || !inv.Empty() {
		t.Fatal("empty entry retained")
	}
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		a, _ := p.Inventory().Item(0)
		b, _ := p.Inventory().Item(1)
		if a.Count() != 64 || b.Count() != 19 {
			t.Fatalf("expected 64+19, got %d+%d", a.Count(), b.Count())
		}
	})
}

func TestLostExpiryDisplay(t *testing.T) {
	s := coretest.Session(t).Session
	apple := timed.For(item.NewStack(item.Apple{}, 1), 45*time.Second)
	island.AddLost(s, apple)
	inv := island.LostChest(s, "en").Inventory()
	take, _ := inv.Item(0)
	show, _ := inv.Item(54)
	if !take.Comparable(apple) || !strings.Contains(show.CustomName(), "§c!") || !strings.Contains(strings.Join(show.Lore(), " "), "within 1 min") {
		t.Fatalf("display %v, take %v", show, take)
	}
}
