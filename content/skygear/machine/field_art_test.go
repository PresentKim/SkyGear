package machine

import (
	"fmt"
	"testing"
)

func TestFieldMachineModels(t *testing.T) {
	for _, kind := range []string{KindVacuum, KindMiner, KindHarvester} {
		m := Machine{Kind: kind}
		values, perms := m.States()[TierState], m.Permutations()
		if len(values) != 8 || len(perms) != 7 {
			t.Fatalf("%s: expected four idle and four working states", kind)
		}
		for i, value := range values {
			props := m.Properties()
			if i > 0 {
				perm := perms[i-1]
				if perm.Condition != fmt.Sprintf("q.block_state('skygear:tier') == '%s'", value) {
					t.Fatalf("%s: wrong condition for %v", kind, value)
				}
				props = perm.Properties
			}
			if props.Cube || props.Geometry != "geometry.skygear_"+kind {
				t.Fatalf("%s: wrong model for %v", kind, value)
			}
			suffix := ""
			if i >= 2 {
				suffix = fmt.Sprintf("_t%d", i/2)
			}
			wall := "side"
			if i%2 == 1 {
				wall = "side_on"
			}
			for slot, face := range map[string]string{"*": wall, "wall": wall, "lid": "up", "base": "down"} {
				material, ok := props.Textures[slot]
				if !ok || material.Encode()["texture"] != "skygear_"+kind+"_"+face+suffix {
					t.Errorf("%s: incorrect %s material for %v", kind, slot, value)
				}
			}
		}
	}
}
