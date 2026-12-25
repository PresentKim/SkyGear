// Command quickmatch writes assets/resourcepack/inventoryui/ui/sg_quick_match.json, the
// part of the take all and put all bar (ui/sg_quick.json) that puts only
// what the container already holds and takes only what the player already
// holds. JSON UI has no loops, so the controls that read every slot are
// written out here. Run it from the repository root: go run ./tools/quickmatch
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const out = "assets/resourcepack/inventoryui/ui/sg_quick_match.json"

// containerSlots is how many container slots an inventory slot is compared
// with: a large chest.
const containerSlots = 54

// group is how many slots one join binding puts together, so no expression
// grows long (a small chest and a large chest fill whole groups).
const group = 9

// The controls that join the items of the container's slots, the player's
// inventory and the hotbar; the slot moves read the joined strings from them
// (source_control_name searches the screen from its root, so the names are
// used by no other control).
const (
	containerIDs = "sg_quick_ids"
	inventoryIDs = "sg_quick_inventory_ids"
	hotbarIDs    = "sg_quick_hotbar_ids"
)

func main() {
	b, err := build()
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// view returns a binding that writes the expression source to target.
func view(source, target string) map[string]any {
	return map[string]any{
		"binding_type":         "view",
		"source_property_name": source,
		"target_property_name": target,
	}
}

// read returns a binding that writes a property of another control to target.
func read(control, source, target string) map[string]any {
	b := view(source, target)
	b["source_control_name"] = control
	return b
}

// itemIDs returns the control that joins the items of the first n slots of
// collection in #sg_ids. Each slot is a control named prefix and its index, so
// the bindings can read it.
func itemIDs(prefix, collection string, n int) map[string]any {
	var cells []any
	var bindings []any
	// Until a binding writes them, a slot is x (no item id) and a group
	// or the joined string an empty field (never '', which is no string
	// to join onto).
	bag := map[string]any{"#sg_ids": "|"}
	var parts []string
	for k := range n {
		name := fmt.Sprintf("%s%d", prefix, k)
		// collection_index is taken only where a definition is used, not
		// in a control defined in place.
		cells = append(cells, map[string]any{
			name + "@sg_quick_match.slot_id": map[string]any{"collection_index": k, "$ids_collection": collection},
		})
		id := fmt.Sprintf("#c%d", k)
		bindings = append(bindings, read(name, "#item_id_aux", id))
		bag[id] = "x"
	}
	// '|' + id for every slot of a group: a string from the first '|' on,
	// so the numbers are joined as text, not added.
	for g := 0; g < n; g += group {
		var terms []string
		for k := g; k < min(g+group, n); k++ {
			terms = append(terms, fmt.Sprintf("'|' + #c%d", k))
		}
		target := fmt.Sprintf("#sg_ids%d", g/group)
		bindings = append(bindings, view("("+strings.Join(terms, " + ")+")", target))
		bag[target] = "|"
		parts = append(parts, target)
	}
	// |id|id|...|id| with a '|' on both sides of every id, so one id is
	// never found inside a longer one.
	bindings = append(bindings, view("("+strings.Join(parts, " + ")+" + '|')", "#sg_ids"))
	return map[string]any{
		"type":            "stack_panel",
		"size":            []int{0, 0},
		"collection_name": collection,
		"property_bag":    bag,
		"bindings":        bindings,
		"controls":        cells,
	}
}

// matchMove returns the quick move of a slot, shown (and so pressed) only
// while the expression visible holds. The bindings of ids write #sg_ids, the
// joined items to look in, and #sg_rest is that string without the item of the
// slot: it differs from #sg_ids when the item is there. The removal and the
// comparison are separate bindings. bag has the first values of what ids
// writes.
func matchMove(bag map[string]any, ids []any, visible string) map[string]any {
	bag["#sg_ids"], bag["#sg_rest"] = "|", "|"
	bindings := []any{
		map[string]any{"binding_type": "collection_details", "binding_collection_name": "$moves_collection"},
		map[string]any{
			"binding_name":            "#item_id_aux",
			"binding_name_override":   "#ia",
			"binding_type":            "collection",
			"binding_collection_name": "$moves_collection",
		},
	}
	bindings = append(bindings, ids...)
	bindings = append(bindings,
		view("(#sg_ids - ('|' + #ia + '|'))", "#sg_rest"),
		view(visible, "#visible"),
	)
	return map[string]any{
		"type":                     "button",
		"size":                     []string{"100%", "100%"},
		"layer":                    90,
		"always_listen_to_input":   true,
		"consume_hover_events":     false,
		"default_focus_precedence": -2,
		"property_bag":             bag,
		"bindings":                 bindings,
		"button_mappings": []any{
			map[string]any{"from_button_id": "button.menu_select", "to_button_id": "button.container_auto_place", "mapping_type": "pressed", "consume_event": false},
			map[string]any{"from_button_id": "button.menu_ok", "to_button_id": "button.container_auto_place", "mapping_type": "focused", "consume_event": false},
		},
	}
}

// build returns the contents of sg_quick_match.json.
func build() ([]byte, error) {
	// The slots a machine window lets the player take from.
	filter := view("$moves_filter", "#sg_kept")
	filter["ignored"] = "($moves_filter = '')"

	take := matchMove(map[string]any{"#sg_inventory": "|", "#sg_hotbar": "|", "#sg_kept": true}, []any{
		read(inventoryIDs, "#sg_ids", "#sg_inventory"),
		read(hotbarIDs, "#sg_ids", "#sg_hotbar"),
		view("(#sg_inventory + #sg_hotbar)", "#sg_ids"),
		filter,
	}, "(#sg_kept and (not (#sg_rest = #sg_ids)))")
	take["$moves_filter|default"] = ""

	doc := map[string]any{
		"namespace": "sg_quick_match",
		// The items of the slots, joined in one string once for every slot
		// move.
		"container_ids": itemIDs("sg_quick_c", "container_items", containerSlots),
		"inventory_ids": itemIDs("sg_quick_i", "inventory_items", 27),
		"hotbar_ids":    itemIDs("sg_quick_h", "hotbar_items", 9),
		"slot_id": map[string]any{
			"type": "panel",
			"size": []int{0, 0},
			"bindings": []any{map[string]any{
				"binding_name":            "#item_id_aux",
				"binding_type":            "collection",
				"binding_collection_name": "$ids_collection",
			}},
		},
		// match_move puts what the container holds, match_take takes what
		// the player holds.
		"match_move": matchMove(map[string]any{}, []any{read(containerIDs, "#sg_ids", "#sg_ids")}, "(not (#sg_rest = #sg_ids))"),
		"match_take": take,
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
