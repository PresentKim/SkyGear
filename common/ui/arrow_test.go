package ui

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"

	"github.com/presentkim/skygear/common/invui"
)

func TestArrowMovesFromTheChosenCell(t *testing.T) {
	pg := newMenuPage(invui.KeySplit)
	for i := 0; i < 3*invui.SplitColumns; i++ {
		pg.cell(i, dSlot{ID: string(rune('a' + i)), Selected: i == invui.SplitColumns+1}, invui.KindRow, invui.KindStatic)
		pg.pressAt(i, invui.SplitPress0+i)
	}
	pg.ids[invui.SlotNext] = "next"
	for _, c := range []struct {
		dx, dy int
		want   string
	}{
		{1, 0, string(rune('a' + invui.SplitColumns + 2))},
		{0, -1, "b"},
		{0, 1, string(rune('a' + 2*invui.SplitColumns + 1))},
	} {
		if got := pg.arrow(c.dx, c.dy); got != c.want {
			t.Errorf("arrow(%d, %d) = %q, want %q", c.dx, c.dy, got, c.want)
		}
	}
}

func TestChosenSplitCellKeepsItsTooltip(t *testing.T) {
	pg := newMenuPage(invui.KeySplit)
	pg.cell(0, dSlot{ID: "x", Tip: "tip", Selected: true}, invui.KindRow, invui.KindStatic)
	pg.pressAt(0, invui.SplitPress0)
	press := invui.Cell0 + invui.SplitPress0
	if got, want := pg.items[press].CustomName(), pg.items[invui.Cell0].CustomName(); got != want {
		t.Errorf("press slot is named %q, want %q", got, want)
	}
	if id, ok := pg.ids[press]; ok {
		t.Errorf("press slot presses %q", id)
	}
}

func TestArrowPagesPastTheSplitGridsEdge(t *testing.T) {
	pg := newMenuPage(invui.KeySplit)
	pg.cell(invui.SplitColumns-1, dSlot{ID: "x", Selected: true}, invui.KindRow, invui.KindStatic)
	pg.ids[invui.SlotNext] = "next"
	if got := pg.arrow(1, 0); got != "next" {
		t.Errorf("arrow right = %q", got)
	}
}

func TestMenuFooterPager(t *testing.T) {
	for page := range 3 {
		l := newOreLayout()
		target := -1
		footer := FooterPager("counter", page, 3, func(_ *player.Player, _ *world.Tx, i int) { target = i })
		d := l.menuRows(dChrome{}, "", []Option{{Label: "A"}, footer, {Label: "B"}})
		pg := menuPageOf("menu", d)
		if len(d.Items) != 2 || !strings.Contains(pg.items[invui.SlotInfo].CustomName(), "counter") || invui.LayoutOf(pg.items[invui.SlotKey].CustomName()) != invui.KeyPaged {
			t.Fatal("footer did not bind separately from scrolling rows")
		}
		for slot, to := range map[int]int{invui.SlotPrev: page - 1, invui.SlotNext: page + 1} {
			id := pg.ids[slot]
			if to < 0 || to >= 3 {
				if id != "" || !strings.Contains(pg.items[slot].CustomName(), invui.KindStatic) {
					t.Fatalf("page %d has active out-of-bounds arrow", page)
				}
				continue
			}
			if l.runs[id] == nil {
				t.Fatalf("missing arrow to %d", to)
			}
			l.runs[id](nil, nil)
			if target != to {
				t.Fatalf("got %d, want %d", target, to)
			}
		}
	}
}

func TestTabShortcutsMatchTap(t *testing.T) {
	for n := 1; n <= invui.Tabs+1; n++ {
		for selected := 0; selected < n; selected++ {
			tabs := make([]dTab, n)
			for i := range tabs {
				tabs[i] = dTab{ID: string(rune('a' + i)), On: i == selected}
			}
			pg := newMenuPage(invui.KeyMenu)
			pg.chrome(dChrome{Tabs: tabs})
			pg.faces()
			count := min(n, invui.Tabs)
			for i, step := range []int{-1, 1} {
				want := ""
				if selected < count && count > 1 {
					want = pg.ids[invui.TabBtn0+(selected+count+step)%count]
				}
				if got := pg.ids[invui.TabIcon0+i]; got != want {
					t.Fatalf("%d tabs active %d step %d got %q want %q", n, selected, step, got, want)
				}
			}
		}
	}
}
