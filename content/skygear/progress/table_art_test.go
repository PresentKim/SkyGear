package progress

import "testing"

func TestResearchTableArt(t *testing.T) {
	table := ResearchTable{}
	if id, states := table.EncodeBlock(); id != "skygear:research_table" || len(states) != 0 {
		t.Fatalf("research table must keep its single state, got %s %v", id, states)
	}
	props := table.Properties()
	if props.Cube || props.Geometry != "geometry.skygear_research_table" {
		t.Fatalf("unexpected table geometry %q", props.Geometry)
	}
	for slot, suffix := range map[string]string{
		"*": "side", "wall": "side", "front": "front",
		"desk": "desk", "lid": "up", "base": "down",
	} {
		m, ok := props.Textures[slot]
		if !ok || m.Encode()["texture"] != "skygear_research_table_"+suffix {
			t.Errorf("invalid research table material %q", slot)
		}
	}
}
