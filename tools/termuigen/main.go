// Command termuigen writes assets/resourcepack/skygear/ui/sg_terminal.json,
// the storage network terminal's window (content/skygear/netstore): every
// slot of termlayout at its fixed collection index, which JSON UI cannot loop
// over. Run it from the repository root: go run ./tools/termuigen
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/content/skygear/netstore/termlayout"
)

const out = "assets/resourcepack/skygear/ui/sg_terminal.json"

type obj = map[string]any

const columns = 9

func slots(typ, orientation string, size []any, children []any) obj {
	o := obj{"type": typ, "size": size, "collection_name": "container_items", "controls": children}
	if orientation != "" {
		o["orientation"] = orientation
	}
	return o
}

func at(name, def string, index int, props obj) obj {
	if props == nil {
		props = obj{}
	}
	props["collection_index"] = index
	return obj{name + "@sg_terminal." + def: props}
}

func main() {
	text := "(#hover_text - '§o' - '§f')"
	count := fmt.Sprintf("('%%.%ds' * %s)", 3*invui.CountChars, text)
	d := obj{"namespace": "sg_terminal"}
	d["none"] = obj{"type": "panel", "size": []any{0, 0}}

	// A kind's picture: the slot's frame, the item and its count.
	d["show"] = obj{"type": "panel", "size": []any{18, 18}, "controls": []any{
		obj{"bg": obj{"type": "image", "texture": "textures/ui/cell_image", "size": []any{18, 18}}},
		obj{"item": obj{
			"type": "custom", "renderer": "inventory_item_renderer", "size": []any{16, 16}, "layer": 2,
			"property_bag": obj{"#item_id_aux": 0},
			"bindings":     []any{obj{"binding_type": "collection", "binding_collection_name": "container_items", "binding_name": "#item_id_aux", "binding_condition": "always"}},
		}},
		obj{"warning": obj{"type": "label", "text": "§c!", "layer": 21, "shadow": true, "anchor_from": "top_left", "anchor_to": "top_left", "offset": []any{2, 1}, "bindings": []any{obj{"binding_type": "view", "source_control_name": "$sg_kind_latch", "source_property_name": "(not ((#saved - '§c! §r') = #saved))", "target_property_name": "#visible"}}}},
		obj{"count@sg_machine.net_count": obj{}},
		obj{"count_long@sg_machine.net_count_long": obj{}},
	}}

	// The tooltip of a kind: its show slot's name after the count text, and
	// its lore, wrapped.
	readName := obj{"binding_type": "view", "source_control_name": "$sg_kind_latch", "source_property_name": "#saved", "target_property_name": "#hover_text"}
	d["tip"] = obj{
		"type": "image", "texture": "textures/ui/sg/tooltip", "size": []any{158, "100%c + 8px"}, "layer": 30,
		"allow_clipping": false, "anchor_from": "top_left", "anchor_to": "top_left",
		"bindings": []any{
			readName,
			obj{"binding_type": "view", "source_property_name": "(not (#hover_text = ''))", "target_property_name": "#visible"},
		},
		"controls": []any{obj{"l": obj{
			"type": "label", "localize": false, "color": []any{1, 1, 1}, "shadow": true, "size": []any{150, "default"},
			"offset": []any{4, 4}, "anchor_from": "top_left", "anchor_to": "top_left", "text": "#text",
			"bindings": []any{
				readName,
				obj{"binding_type": "view", "source_property_name": "(" + text + " - " + count + ")", "target_property_name": "#text"},
			},
		}}},
	}
	d["take_hover"] = obj{"type": "panel", "size": []any{18, 18}, "controls": []any{
		obj{"highlight@common.highlight_slot": obj{}},
		obj{"tip@sg_terminal.tip": obj{
			"anchor_from": "$tip_from", "anchor_to": "$tip_to", "offset": "$tip_offset",
		}},
	}}

	// A take slot: the vanilla slot, clicked as any chest's, drawn only
	// as the hover over its kind's picture.
	d["take@chest.chest_grid_item"] = obj{
		"$item_renderer": "sg_terminal.none", "$background_images": "sg_machine.no_bg",
		"$stack_count_required": false, "$durability_bar_required": false, "$storage_bar_required": false,
		"$highlight_control": "sg_terminal.take_hover",
	}

	// Lost-and-found only routes to the backpack. Do not inherit the
	// vanilla cursor pickup, swap or drag mappings from the terminal.
	d["recover"] = obj{
		"type": "button", "size": []any{18, 18}, "layer": 3,
		"focus_enabled": true, "focus_magnet_enabled": true,
		"default_control": "idle", "hover_control": "hover", "pressed_control": "pressed",
		"controls": []any{obj{"idle@sg_terminal.none": obj{}}, obj{"hover@sg_terminal.take_hover": obj{}}, obj{"pressed@common.highlight_slot": obj{}}},
		"bindings": []any{obj{"binding_type": "collection_details", "binding_collection_name": "container_items"}},
		"button_mappings": []any{
			obj{"from_button_id": "button.menu_select", "to_button_id": "button.container_auto_place", "mapping_type": "pressed"},
			obj{"from_button_id": "button.menu_ok", "to_button_id": "button.container_auto_place", "mapping_type": "focused"},
			obj{"from_button_id": "button.menu_secondary_select", "to_button_id": "button.container_auto_place_one", "mapping_type": "pressed"},
			obj{"from_button_id": "button.controller_select", "to_button_id": "button.container_auto_place_one", "mapping_type": "pressed"},
			obj{"from_button_id": "button.controller_secondary_select", "to_button_id": "button.drop_one", "mapping_type": "pressed"},
			// Shift-click sends a distinct signal even when the backpack is full.
			// lostHandler cancels the drop and transfers the aggregate instead.
			obj{"from_button_id": "button.menu_auto_place", "to_button_id": "button.drop_one", "mapping_type": "pressed"},
			obj{"to_button_id": "button.container_slot_hovered", "mapping_type": "pressed"},
		},
	}
	d["list"] = kindList(termlayout.Kinds, termlayout.Take0, termlayout.Show0, "take")
	// Lost-and-found has six fixed rows, without inserts or terminal controls.
	d["lost_list"] = kindList(54, 0, 54, "recover")
	d["lost_panel"] = lostList()

	buttons := []any{}
	for i := 0; i < termlayout.Buttons; i++ {
		switch termlayout.Button0 + i {
		case termlayout.Info, termlayout.Prev, termlayout.Next:
			continue
		}
		buttons = append(buttons, obj{fmt.Sprintf("b%d@sg_machine.net_button", i): obj{"collection_index": termlayout.Button0 + i}})
	}

	// The bar above the window's top right: the info button left of the
	// close button.
	d["bar"] = obj{
		"type": "image", "texture": "textures/ui/toolbar_background", "size": []any{"100%c + 14px", 22},
		"offset": []any{0, -22}, "anchor_from": "top_right", "anchor_to": "top_right", "layer": 3,
		"controls": []any{obj{"row": obj{
			"type": "stack_panel", "orientation": "horizontal", "size": []any{"100%c", 22}, "offset": []any{7, 0},
			"anchor_from": "top_left", "anchor_to": "top_left",
			"controls": []any{
				obj{"info": slots("stack_panel", "vertical", []any{18, 22}, []any{
					obj{"b@sg_machine.bar_button": obj{"collection_index": termlayout.Info}},
				})},
				obj{"close": obj{"type": "panel", "size": []any{22, 22}, "controls": []any{
					obj{"x@common.light_close_button": obj{"$close_button_offset": []any{0, 0}, "size": []any{15, 15}, "anchor_from": "center", "anchor_to": "center"}},
				}}},
			},
		}}},
	}

	// The pager lives above the left edge, opposite help and close.
	// Page buttons issue a single cancelled drop, without selecting a slot.
	d["page_button"] = obj{"type": "button", "size": []any{18, 18}, "layer": 5,
		"property_bag": obj{"#inventory_selected_item": 0},
		"bindings": []any{
			obj{"binding_type": "collection_details", "binding_collection_name": "container_items"},
			obj{"binding_type": "collection", "binding_collection_name": "container_items", "binding_name": "#item_id_aux"},
			obj{"binding_type": "view", "source_property_name": "(#item_id_aux > 0)", "target_property_name": "#visible"},
			obj{"binding_type": "global", "binding_name": "#inventory_selected_item"},
			obj{"binding_type": "view", "source_property_name": "((#inventory_selected_item = 0) or (#inventory_selected_item = -1))", "target_property_name": "#enabled"}},
		"button_mappings": []any{
			obj{"from_button_id": "button.menu_select", "to_button_id": "button.drop_one", "mapping_type": "pressed"},
			obj{"from_button_id": "button.menu_ok", "to_button_id": "button.drop_one", "mapping_type": "focused"}},
		"hover_control": "highlight", "controls": []any{
			obj{"highlight@common.highlight_slot": obj{}},
			obj{"icon": obj{"type": "custom", "renderer": "inventory_item_renderer", "size": []any{16, 16}, "layer": 2, "bindings": []any{obj{"binding_type": "collection", "binding_collection_name": "container_items", "binding_name": "#item_id_aux"}}}},
		}}
	arrow := func(name string, index int) obj {
		return obj{name: slots("collection_panel", "", []any{18, 18}, []any{at("icon", "page_button", index, nil)})}
	}
	counter := slots("collection_panel", "", []any{48, 18}, []any{
		obj{"number@sg_menu.latch": obj{"type": "label", "size": []any{48, 12}, "text_alignment": "center", "collection_index": termlayout.Page, "layer": 4, "text": "#saved", "localize": false, "color": []any{1, 1, 1}}},
	})
	d["slots"] = obj{"type": "panel", "size": []any{170, 90}, "anchor_from": "top_left", "anchor_to": "top_left", "controls": []any{
		obj{"list@sg_terminal.list": obj{"offset": []any{4, 0}}},
		obj{"pager": obj{"type": "image", "texture": "textures/ui/toolbar_background", "anchor_from": "top_left", "anchor_to": "top_left", "offset": []any{-7, -43}, "size": []any{92, 22}, "layer": 3, "controls": []any{
			obj{"row": obj{"type": "stack_panel", "orientation": "horizontal", "size": []any{84, 18}, "controls": []any{arrow("prev", termlayout.Prev), obj{"page": counter}, arrow("next", termlayout.Next)}}},
		}}},
		obj{"buttons": obj{
			"type": "image", "texture": "textures/ui/toolbar_background", "size": []any{26, "100%c + 8px"},
			"anchor_from": "top_left", "anchor_to": "top_right", "offset": []any{-10, -21},
			"controls": []any{obj{"column": with(slots("stack_panel", "vertical", []any{18, "100%c"}, buttons), obj{"offset": []any{4, 4}, "anchor_from": "top_left", "anchor_to": "top_left"})}},
		}},
	}}

	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		panic(err)
	}
	text = strings.NewReplacer(`>`, ">", `<`, "<", `&`, "&").Replace(string(b))
	if err := os.WriteFile(out, []byte(text+"\n"), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", out)
}

func with(o obj, props obj) obj {
	for k, v := range props {
		o[k] = v
	}
	return o
}

// Count occupied display slots, including holes left by partial recovery.
// Keep the six row sums small enough for the client's expression parser.
func lostList() obj {
	var reads []any
	var rows []string
	for row := range 6 {
		var terms []string
		for col := range columns {
			i := row*columns + col
			key := fmt.Sprintf("#occupied%d", i)
			reads = append(reads, obj{"binding_type": "view", "source_control_name": fmt.Sprintf("sg_kind_54_%d", i), "source_property_name": "((not (#saved = '')) * 1)", "target_property_name": key})
			terms = append(terms, key)
		}
		key := fmt.Sprintf("#row%d", row)
		reads = append(reads, obj{"binding_type": "view", "source_property_name": "(" + strings.Join(terms, " + ") + ")", "target_property_name": key})
		rows = append(rows, key)
	}
	reads = append(reads, obj{"binding_type": "view", "source_property_name": "(" + strings.Join(rows, " + ") + ")", "target_property_name": "#kinds"})
	return obj{"type": "panel", "size": []any{162, 108}, "anchor_from": "top_left", "anchor_to": "top_left", "controls": []any{
		obj{"list@sg_terminal.lost_list": obj{}},
		obj{"sg_lost_total": obj{"type": "panel", "size": []any{0, 0}, "property_bag": obj{"#kinds": 0}, "bindings": reads}},
		obj{"count": obj{"type": "label", "layer": 6, "text": "#text", "localize": false, "anchor_from": "top_right", "anchor_to": "top_right", "offset": []any{0, -17}, "color": []any{0.8, 0.8, 0.8}, "bindings": []any{obj{"binding_type": "view", "source_control_name": "sg_lost_total", "source_property_name": "#kinds", "target_property_name": "#total"}, obj{"binding_type": "view", "source_property_name": "('§7' + #total + ' / 54')", "target_property_name": "#text"}}}},
		obj{"empty": obj{"type": "image", "texture": "textures/ui/sg/tooltip", "size": []any{"100%c + 12px", 18}, "layer": 25, "bindings": []any{obj{"binding_type": "view", "source_control_name": "sg_lost_total", "source_property_name": "(#kinds = 0)", "target_property_name": "#visible"}}, "controls": []any{obj{"message": obj{"type": "label", "text": "sgquick.lost.empty", "layer": 1}}}}},
	}}
}

// Gate the parent instead of replacing the vanilla slot's own bindings.
func cursorTarget(slot obj, carrying bool) obj {
	empty := "((#inventory_selected_item = 0) or (#inventory_selected_item = -1))"
	if carrying {
		empty = "(not " + empty + ")"
	}
	return with(slots("stack_panel", "vertical", []any{18, 18}, []any{slot}), obj{
		"property_bag": obj{"#inventory_selected_item": 0},
		"bindings":     []any{obj{"binding_type": "global", "binding_name": "#inventory_selected_item"}, obj{"binding_type": "view", "source_property_name": empty, "target_property_name": "#visible"}},
	})
}

func kindList(kinds, take0, show0 int, action string) obj {
	rows := []any{}
	for r := 0; r*columns < kinds; r++ {
		cells := []any{}
		for c := 0; c < columns; c++ {
			k := r*columns + c
			// The display and click targets use different slots. Both read the
			// same display name, even if the highlight has just been created.
			name := fmt.Sprintf("sg_kind_%d_%d", show0, k)
			show := at("show", "show", show0+k, obj{"$sg_kind_latch": name})
			latch := obj{name + "@sg_menu.latch": obj{"collection_index": show0 + k}}
			from, to, dx := "top_right", "top_left", 4
			if c >= columns/2 {
				from, to, dx = to, from, -4
			}
			take := at("take", action, take0+k, obj{"$sg_kind_latch": name, "$tip_from": from, "$tip_to": to, "$tip_offset": []any{dx, 0}})
			targets := []any{obj{"s": slots("stack_panel", "vertical", []any{18, 18}, []any{latch, show})}}
			if action == "take" {
				put := at("put", "take", termlayout.Insert0+k, obj{"$sg_kind_latch": name, "$tip_from": from, "$tip_to": to, "$tip_offset": []any{dx, 0}})
				targets = append(targets, obj{"t": cursorTarget(take, false)}, obj{"p": cursorTarget(put, true)})
			} else {
				targets = append(targets, obj{"t": slots("stack_panel", "vertical", []any{18, 18}, []any{take})})
			}
			cells = append(cells, obj{fmt.Sprintf("c%d", c): obj{"type": "panel", "size": []any{18, 18}, "controls": targets}})
		}
		rows = append(rows, obj{fmt.Sprintf("r%d", r): obj{"type": "stack_panel", "orientation": "horizontal", "size": []any{columns * 18, 18}, "controls": cells}})
	}
	return obj{"type": "stack_panel", "orientation": "vertical", "size": []any{columns * 18, "100%c"}, "anchor_from": "top_left", "anchor_to": "top_left", "controls": rows}

}
