package ui

import (
	"github.com/presentkim/skygear/common/invui"
	"testing"
)

func TestGuideScrollSlots(t *testing.T) {
	d := guideData{rows: make([][]dCell, invui.GuideRows)}
	for i := range d.rows {
		d.rows[i] = make([]dCell, invui.GridColumns)
	}
	d.rows[invui.GuideRows-1][invui.GridColumns-1] = dCell{K: "slot", Slot: &dSlot{ID: "last"}}
	d.selector = []dCell{{K: "slot", Slot: &dSlot{ID: "selector"}}}
	for i := range invui.GuideScrolls {
		d.scroll = i
		pg := guidePage(d)
		if got := pg.items[invui.SlotGame].CustomName(); got != invui.GuideScrollKey(i) {
			t.Fatalf("scroll %d routed to %q", i, got)
		}
	}
	pg := guidePage(d)
	last := invui.Cell0 + invui.GridColumns*invui.GuideRows - 1
	if pg.ids[last] != "last" || pg.ids[last+1] != "selector" {
		t.Fatal("selector overlaps scroll grid")
	}
	if !pg.items[invui.SlotPrev].Empty() || !pg.items[invui.SlotNext].Empty() {
		t.Fatal("unexpected paging")
	}
}
