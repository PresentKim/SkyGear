package codex

import (
	"slices"
	"testing"

	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/ui"
)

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
	if len(pages) != 4 {
		t.Fatal(len(pages))
	}
	for i, n := range []int{3, 4, 5, 3} {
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
