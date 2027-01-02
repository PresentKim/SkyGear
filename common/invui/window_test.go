package invui

import (
	"slices"
	"testing"

	"github.com/df-mc/dragonfly/server/event"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/chestui"
)

func BenchmarkRefreshGrid(b *testing.B) {
	w := &window{st: chestui.NewStorage(WindowSize, Marker)}
	items := make([]item.Stack, Size)
	layout := KeyGrid
	b.ReportAllocs()
	for b.Loop() {
		w.refresh(layout, items)
	}
}

func TestPressStaysOnOriginalPage(t *testing.T) {
	w := &window{open: true, layout: KeyMenu, size: Size}
	at, _ := Place(KeyMenu, RowBtn0)
	calls := 0
	w.press = func(_ *player.Player, _ *world.Tx, v int) {
		if v != RowBtn0 {
			t.Fatalf("got slot %d", v)
		}
		calls++
		w.page++
	}
	w.dispatch(nil, nil, 0, at)
	w.dispatch(nil, nil, 0, at)
	w.quiet = true
	w.dispatch(nil, nil, 1, at)
	w.open, w.quiet = false, false
	w.dispatch(nil, nil, 1, at)
	if calls != 1 {
		t.Fatalf("got %d presses", calls)
	}
}

func TestMenuItemsNeverMove(t *testing.T) {
	h := handler{}
	for _, handle := range []func(*inventory.Context, int, item.Stack){h.HandleDrop, h.HandleTake, h.HandlePlace} {
		ctx := event.C[inventory.Holder](nil)
		handle(ctx, 0, item.NewStack(item.Paper{}, 1))
		if !ctx.Cancelled() {
			t.Fatal("menu item movement was not cancelled")
		}
	}
}

func TestLobbyGuideReturnsWithoutReopening(t *testing.T) {
	if !slices.Equal(windowLayouts(KeyMenu+KeyList+KeyLobby), LayoutsFor(KeyHome)) {
		t.Fatal("guide cannot return to home in place")
	}
	for _, layout := range []string{KeyMenu, KeyQuest, KeyPlane} {
		if !slices.Equal(windowLayouts(layout), LayoutsFor(layout)) {
			t.Fatalf("unrelated layout %s changed", layout)
		}
	}
}

func TestRefreshClearsRowsAndKeepsLobby(t *testing.T) {
	w := &window{st: chestui.NewStorage(WindowSize, Marker)}
	items := make([]item.Stack, Size)
	items[RowBtn0] = item.NewStack(item.Apple{}, 1).WithCustomName("home")
	w.refresh(KeyHome, items)
	items[RowBtn0] = items[RowBtn0].WithCustomName("overlay")
	w.refresh(KeyMenu, items)
	check := func(layout, want string) {
		at, _ := Place(layout, RowBtn0)
		it, _ := w.st.Inventory().Item(at)
		if it.CustomName() != want {
			t.Fatalf("%s got %q want %q", layout, it.CustomName(), want)
		}
	}
	check(KeyMenu, "overlay")
	w.refresh(KeyMenu, items[:RowBtn0])
	check(KeyMenu, "")
	check(KeyHome, "home")
}
