package machine

import (
	"fmt"
	"testing"
)

func TestLaboratoryFinishes(t *testing.T) {
	m := Machine{Kind: KindLab}
	states := m.States()[TierState]
	perms := m.Permutations()
	if len(states) != 248 || len(perms) != 247 {
		t.Fatal("expected four tiers with idle and working states")
	}
	for i, value := range states[:8] {
		props := m.Properties()
		if i > 0 {
			p := perms[i-1]
			if p.Condition != fmt.Sprintf("q.block_state('skygear:tier') == '%d'", i) {
				t.Fatal(p.Condition)
			}
			props = p.Properties
		}
		if props.Geometry != "geometry.skygear_laboratory" || props.Cube || value != fmt.Sprint(i) {
			t.Fatal("invalid model", i)
		}
		suffix := ""
		if i >= 2 {
			suffix = fmt.Sprintf("_t%d", i/2)
		}
		front := "front"
		if i%2 == 1 {
			front += "_on"
		}
		for slot, face := range map[string]string{"*": "side", "wall": "side", "front": front, "lid": "up", "base": "down", "rear": "back"} {
			material, ok := props.Textures[slot]
			if !ok || material.Encode()["texture"] != "skygear_laboratory_"+face+suffix {
				t.Fatalf("state %v material %s", i, slot)
			}
		}
	}
}

func TestFlaskStates(t *testing.T) {
	m := Machine{Kind: KindLab}
	values, perms := m.States()[TierState], m.Permutations()
	seen := map[uint64]bool{}
	for i, look := range labLooks() {
		index := i + labFinishes
		_, h := look.Hash()
		_, encoded := look.EncodeBlock()
		value := values[index].(string)
		if seen[h] || int(h) != index || encoded[TierState] != value || values[index-1].(string) >= value {
			t.Fatalf("unsorted or conflicting state %d: %v", index, value)
		}
		seen[h] = true
		perm := perms[index-1]
		if perm.Condition != fmt.Sprintf("q.block_state('skygear:tier') == '%s'", value) || perm.Properties.Geometry != "geometry.skygear_laboratory" {
			t.Fatal(value)
		}
		name := fmt.Sprintf("skygear_flask_%s_%d", labPigments[look.Content-1], look.Fill)
		if look.Active {
			name += "_on"
		}
		if perm.Properties.Textures["liquid"].Encode()["texture"] != name {
			t.Fatal(value, name)
		}
		ref := lookProperties(KindLab, look.Tier, look.Active)
		for key, material := range ref.Textures {
			if key != "liquid" && material.Encode()["texture"] != perm.Properties.Textures[key].Encode()["texture"] {
				t.Fatal(value, key)
			}
		}
	}
}
