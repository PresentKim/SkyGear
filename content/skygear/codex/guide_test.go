package codex

import (
	"slices"
	"testing"

	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/farm"
)

func TestCodexScrollViews(t *testing.T) {
	if codexNoTab+1 != 0 || int(CodexTabCount)+1 != invui.GuideScrolls {
		t.Fatal("expected one detail view and one scroll view per tab")
	}
}

func TestIndexRange(t *testing.T) {
	for _, n := range []int{0, 1, indexSize, indexSize + 1, 605} {
		next := 0
		for p := 0; ; p++ {
			first, end, pages := indexRange(n, p)
			if first != next || end-first > indexSize || end > n {
				t.Fatal(n, p, first, end)
			}
			next = end
			if p+1 == pages {
				a, b, _ := indexRange(n, p+1)
				if next != n || a != first || b != end {
					t.Fatal(n, p, next)
				}
				break
			}
		}
	}
}

func TestRecipePages(t *testing.T) {
	block := func(name string, n int) codexBlock {
		b := codexBlock{name: name}
		for range n {
			b.Rows = append(b.Rows, BlankRow())
		}
		return b
	}
	pages := recipePages(nil, "ko", []codexBlock{block("A", 2), block("A", 3), block("B", 6)})
	if len(pages) != 2 {
		t.Fatal(len(pages))
	}
	for i, n := range []int{6, 7} {
		if len(pages[i]) != n || !pages[i][0][(invui.GridColumns-ui.BoardColumns)/2].IsText() {
			t.Fatal(i, len(pages[i]))
		}
	}
}

func TestSelectorRoom(t *testing.T) {
	if max(len(SieveInputs()), len(Processes())) > invui.GridColumns-4 {
		t.Fatal("selector label overlaps icons")
	}
}

func TestMeshDropsReflow(t *testing.T) {
	for _, in := range SieveInputs() {
		for _, card := range SieveCards(nil, "ko", in) {
			b := namedBlock("ko", card.Head, card, 5)
			var want, got []string
			for _, r := range card.Rows {
				for _, cell := range r[2:] {
					if sl, ok := cell.SlotOf(); ok {
						want = append(want, sl.Tip)
					}
				}
			}
			for i, r := range b.Rows {
				if i > 0 && !r[0].IsBlank() {
					t.Fatal("repeated mesh")
				}
				for _, cell := range r[6:] {
					if sl, ok := cell.SlotOf(); ok {
						got = append(got, sl.Tip)
					}
				}
			}
			if !slices.Equal(want, got) {
				t.Fatal("drops changed", want, got)
			}
		}
	}
}

func TestCompactRecipeColumns(t *testing.T) {
	var plants []Card
	for _, pk := range farm.PlantKinds {
		plants = append(plants, plantCard(nil, "ko", pk))
	}
	for i, cards := range [][]Card{plants, mobGroup(nil, "ko", 0)} {
		cols := []int{3, 2}[i]
		blocks := packCards(cards, invui.GridColumns)
		if len(blocks) != (len(cards)+cols-1)/cols {
			t.Fatalf("%d recipes packed into %d rows", len(cards), len(blocks))
		}
		n := 0
		for _, b := range blocks {
			for _, r := range b.Rows {
				for i, c := range r {
					if !c.IsArrow() {
						continue
					}
					input, ok := r[i-1].SlotOf()
					if !ok || input.Tip == "" || input.Run == nil {
						t.Fatal("missing interactive input")
					}
					n++
				}
			}
		}
		if n != len(cards) {
			t.Fatal(n, len(cards))
		}
	}
}

func TestDetailLayout(t *testing.T) {
	makeCard := func(name string, h, w int) Card {
		c := Card{name: name}
		for range h {
			row := BlankRow()
			for i := range w {
				row[i] = ui.Frame()
			}
			c.Rows = append(c.Rows, row)
		}
		return c
	}
	cards := []Card{makeCard("A", 3, 5), makeCard("B", 1, 4), makeCard("C", 1, 2)}
	for n := 1; n <= 3; n++ {
		pages := recipePages(nil, "ko", detailBlocks(nil, "ko", cards[:n]))
		if len(pages) != 1 || len(pages[0]) != 4 {
			t.Fatal("unexpected pagination", n)
		}
		heads := 0
		for _, cell := range pages[0][0] {
			if cell.IsText() {
				heads++
			}
		}
		if heads != n {
			t.Fatal("missing heading", n)
		}
	}
	cards[1] = makeCard("B", 1, 8)
	pages := recipePages(nil, "ko", detailBlocks(nil, "ko", cards))
	if len(pages) != 1 {
		t.Fatal("short recipes should stack")
	}
	cells := 0
	for _, row := range pages[0] {
		for _, cell := range row {
			if !cell.IsBlank() {
				cells++
			}
		}
	}
	if cells != 3+15+8+2 {
		t.Fatal("lost recipe cells", cells)
	}
}
