package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/presentkim/skygear/common/invui"
)

// The narrowest GUI a desktop client draws is 376x250 (wiki JSON UI rules
// LAY-47, LAY-78); a top-level window within it is not cut off.
const desktopGUIW, desktopGUIH = 376, 250

func TestQuestWindowFitsTheDesktopGUI(t *testing.T) {
	if questW > desktopGUIW || questH > desktopGUIH {
		t.Fatalf("quest window %dx%d is larger than %dx%d", questW, questH, desktopGUIW, desktopGUIH)
	}
}

func TestQuestCanvasHoldsItsColumns(t *testing.T) {
	canvasW := questW - 12 - questSideW - 4
	for _, g := range invui.QuestGrids {
		// The scroll bar takes 6 pixels of the canvas.
		if w := g[0] * questCellW; w > canvasW-6 {
			t.Errorf("%d columns need %d pixels, the canvas has %d", g[0], w, canvasW-6)
		}
	}
	if laneX+2 > questCellW || laneX < 18 {
		t.Errorf("lane at %d does not fit between an 18 pixel quest and the cell edge %d", laneX, questCellW)
	}
}

func TestSearchFieldBackgroundsStretch(t *testing.T) {
	data, err := json.Marshal(defs()["field_row"])
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{`"keep_ratio":false`, `"nineslice_size":[1,1,1,1]`} {
		if bytes.Count(data, []byte(property)) != 2 {
			t.Errorf("hover and press must both set %s", property)
		}
	}
}
