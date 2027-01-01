package invui

import (
	"testing"

	"github.com/df-mc/dragonfly/server/item"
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
	w.dispatch(nil, nil, 0, 0, menuPress{slot: at})
	w.dispatch(nil, nil, 0, 0, menuPress{slot: at, drop: true})
	if calls != 1 || !w.stale {
		t.Fatalf("calls=%d stale=%v", calls, w.stale)
	}
	w.stale = false
	w.chest++
	w.dispatch(nil, nil, 1, 0, menuPress{slot: at, drop: true})
	w.open = false
	w.dispatch(nil, nil, 1, 1, menuPress{slot: at, drop: true})
	if calls != 1 || w.stale {
		t.Fatalf("closed or replaced chest received input")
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
