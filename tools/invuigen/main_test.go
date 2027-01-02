package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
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
	// The scroll bar takes 6 pixels of the canvas.
	if w := invui.QuestCols * questCellW; w > canvasW-6 {
		t.Errorf("%d columns need %d pixels, the canvas has %d", invui.QuestCols, w, canvasW-6)
	}
	// A turn is seen when the lane stands clear of the quests beside it and
	// of the other lane.
	for _, gap := range []int{laneX - questNode, lane2X - laneX - 2, questCellW - lane2X - 2} {
		if gap < 4 {
			t.Errorf("lanes at %d and %d leave a gap of %d in a cell of %d", laneX, lane2X, gap, questCellW)
		}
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

// The bottom three pixels of a lobby tile are bevel and shadow. Reserve
// eight pixels for one caption at scale 0.79 including the font baseline.
func TestHomeTileCaptionFits(t *testing.T) {
	controls := defs()["home_tile"].(obj)["controls"].([]any)
	button := controls[0].(obj)["b"].(obj)["size"].([]any)
	icon := controls[1].(obj)["i"].(obj)
	caption := controls[2].(obj)["l"].(obj)
	y := caption["offset"].([]any)[1].(int)
	bottom := icon["offset"].([]any)[1].(int) + icon["size"].([]any)[1].(int)
	if y < bottom || y+8 > button[1].(int)-3 {
		t.Fatalf("caption at %d overlaps the icon or bevel", y)
	}
	w := caption["size"].([]any)[0].(int)
	if w < 52 || w > button[0].(int)-6 {
		t.Fatalf("caption width %d leaves no room for the label or padding", w)
	}
}

// walkSlots calls f for every control of the window with the slot it is in
// (-1 for none) and the variables it sees.
func walkSlots(t *testing.T, d obj, f func(path string, c obj, slot int, vars map[string]any)) {
	var walk func(path string, c obj, slot int, vars map[string]any)
	walk = func(path string, c obj, slot int, vars map[string]any) {
		in := maps.Clone(vars)
		value := func(v any) any {
			for {
				name, ok := v.(string)
				if !ok || !strings.HasPrefix(name, "$") {
					return v
				}
				next, ok := vars[name]
				if !ok {
					return v
				}
				v = next
			}
		}
		for k, v := range c {
			if name, ok := strings.CutSuffix(k, "|default"); ok {
				if _, set := in[name]; !set {
					in[name] = v
				}
			} else if strings.HasPrefix(k, "$") {
				in[k] = value(v)
			}
		}
		if i, ok := c["collection_index"]; ok {
			if name, isVar := i.(string); isVar {
				i = in[name]
			}
			n, ok := i.(int)
			if !ok {
				t.Errorf("%s: slot %v is not known", path, c["collection_index"])
				return
			}
			slot = n
		}
		f(path, c, slot, in)
		if content, ok := in["$scrolling_content"].(string); ok && c["$scrolling_content"] != nil {
			walk(path+"/"+content, d[strings.TrimPrefix(content, "sg_menu.")].(obj), slot, in)
		}
		children, _ := c["controls"].([]any)
		for _, ch := range children {
			for name, v := range ch.(obj) {
				child := v.(obj)
				if _, def, ok := strings.Cut(name, "@sg_menu."); ok {
					whole := d[def]
					if whole == nil {
						whole = d[def+"@common.scrolling_panel"]
					}
					if whole == nil {
						t.Errorf("%s/%s: no such definition", path, name)
						continue
					}
					child = maps.Clone(whole.(obj))
					maps.Copy(child, v.(obj))
				}
				walk(path+"/"+name, child, slot, in)
			}
		}
	}
	walk("overlay", d["overlay"].(obj), -1, map[string]any{})
}

// TestSlotTextReadsTheLatchOfItsSlot: every name is read from the latch of
// the slot its control is in, so none goes blank while a button is held.
func TestSlotTextReadsTheLatchOfItsSlot(t *testing.T) {
	built, read := map[string]bool{}, map[string]bool{}
	walkSlots(t, defs(), func(path string, c obj, slot int, vars map[string]any) {
		bindings, _ := c["bindings"].([]any)
		if strings.Contains(path, "/latches/") && slot >= 0 {
			built[path[strings.LastIndex(path, "/")+1:strings.LastIndex(path, "@")]] = true
			return
		}
		for _, b := range bindings {
			b := b.(obj)
			if b["binding_type"] == "collection" && b["binding_name"] == "#hover_text" {
				t.Errorf("%s reads #hover_text itself", path)
			}
			if b["source_control_name"] != latchVar {
				continue
			}
			if vars[latchVar] != latchOf(slot) {
				t.Errorf("%s in slot %d reads %v", path, slot, vars[latchVar])
			}
			read[latchOf(slot)] = true
		}
	})
	if len(read) < 100 {
		t.Fatalf("only %d slots are read", len(read))
	}
	for l := range read {
		if !built[l] {
			t.Errorf("%s is read and not built", l)
		}
	}
}

// TestPressDropsOneItem: every menu press must work with no free inventory slot.
func TestPressDropsOneItem(t *testing.T) {
	data, err := json.Marshal(defs())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{`"button.container_auto_place"`, `"button.container_auto_place_one"`, `"button.drop_all"`, `"button.container_take_all_place_all"`} {
		if bytes.Contains(data, []byte(id)) {
			t.Errorf("a control sends %s", id)
		}
	}
	if !bytes.Contains(data, []byte("button.drop_one")) {
		t.Error("no control presses a slot")
	}
}

func TestLatchReadsFollowVisibility(t *testing.T) {
	shared := slotText()
	d := onlyWhenVisible(obj{
		"label": obj{"bindings": []any{shared, view("#hover_text", "#text")}},
		"gate":  obj{"bindings": []any{shared, view(filled, "#visible")}},
	}).(obj)
	for _, b := range d["label"].(obj)["bindings"].([]any) {
		if b.(obj)["binding_condition"] != "visible" {
			t.Fatal("hidden label still reads its slot")
		}
	}
	for _, b := range d["gate"].(obj)["bindings"].([]any) {
		if b.(obj)["binding_condition"] == "visible" {
			t.Fatal("gate cannot reappear")
		}
	}
	if shared["binding_condition"] != nil {
		t.Fatal("shared binding mutated")
	}
}

func TestMenuShortcuts(t *testing.T) {
	d := defs()
	for name, keys := range map[string][]string{"tab_keys": {"button.menu_tab_left", "button.menu_tab_right"}, "esc_button": {"button.menu_cancel", "button.menu_inventory_cancel"}} {
		data, err := json.Marshal(d[name])
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range keys {
			if bytes.Count(data, []byte(key)) != 1 {
				t.Errorf("%s must bind %s once", name, key)
			}
		}
		if bytes.Count(data, []byte("button.drop_one")) != len(keys) {
			t.Errorf("%s must drop one item", name)
		}
	}
}
