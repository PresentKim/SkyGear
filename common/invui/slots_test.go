package invui

import (
	"slices"
	"testing"
)

func TestCatalogueTabsKeepWindow(t *testing.T) {
	for _, start := range []string{KeyGrid, KeyBoard} {
		layouts := LayoutsFor(start)
		if !slices.Contains(layouts, KeyGrid) || !slices.Contains(layouts, KeyBoard) {
			t.Errorf("catalogue opened with %s must keep search and sieve in one window", start)
		}
	}
}

func TestEveryLayoutFitsTheWindow(t *testing.T) {
	for _, l := range Layouts() {
		if _, end := Region(l); end > WindowSize {
			t.Errorf("%s ends at %d", l, end)
		}
	}
}

func TestSharedLayoutsKeepTheMainScreen(t *testing.T) {
	hFirst, _ := Region(KeyHome)
	for _, l := range Shared[KeyHome] {
		if _, end := Region(l); l != KeyHome && end > hFirst {
			t.Errorf("%s ends at %d over the main screen from %d", l, end, hFirst)
		}
	}
}

func TestPlacesAreDistinct(t *testing.T) {
	for _, l := range Layouts() {
		seen := map[int]bool{}
		for _, v := range append(append([]int{}, Common...), own[l]...) {
			p, ok := Place(l, v)
			if !ok || seen[p] {
				t.Errorf("%s slot %d at %d", l, v, p)
			}
			if got, ok := screenSlot(l, p); !ok || got != v {
				t.Errorf("%s slot %d returned %d, %v", l, v, got, ok)
			}
			seen[p] = true
		}
	}
}

func TestPagedMenuReusesMenuRows(t *testing.T) {
	for _, slot := range rows(Rows) {
		a, ok := Place(KeyPaged, slot)
		b, _ := Place(KeyMenu, slot)
		if !ok || a != b {
			t.Fatalf("shared scrolling row slot %d moved from %d to %d", slot, b, a)
		}
	}
}
