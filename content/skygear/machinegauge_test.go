package skygear

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestPowerColumnReadsLatches checks that the battery and the stop mark of
// machine windows read the slot names through latches, not #hover_text: the
// client empties #hover_text of every slot for a moment on each slot press
// (the wiki's JSON UI rule HOST-50), which made them blink.
func TestPowerColumnReadsLatches(t *testing.T) {
	raw, err := os.ReadFile("../../assets/resourcepack/skygear/ui/sg_machine.json")
	if err != nil {
		t.Fatal(err)
	}
	src := regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(string(raw), "")
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"power_column", "battery", "battery_fill", "when_marked"} {
		body, ok := doc[name]
		if !ok {
			t.Fatalf("%s is missing", name)
		}
		if strings.Contains(string(body), "#hover_text") {
			t.Errorf("%s reads #hover_text", name)
		}
	}
	latch := string(doc["slot_latch"])
	for _, want := range []string{`"#saved"`, `"binding_name_override": "#saved"`, `"binding_condition": "visible"`, `#item_id_aux > 0`} {
		if !strings.Contains(latch, want) {
			t.Errorf("slot_latch lacks %s", want)
		}
	}
	column := string(doc["power_column"])
	for _, latchName := range []string{"sg_gauge_latch", "sg_stop_latch"} {
		if strings.Count(src, `"`+latchName+`@`) != 1 {
			t.Errorf("%s must be defined once: readers find it by name", latchName)
		}
		if !strings.Contains(column, latchName) {
			t.Errorf("power_column lacks %s", latchName)
		}
	}
}
