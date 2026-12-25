package machine

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/df-mc/dragonfly/server/block/customblock"
)

func TestSieveFrameStates(t *testing.T) {
	tiers := []string{"", "string", "flint", "iron", "gold", "diamond", "netherite"}
	loads := []string{"", "gravel", "sand", "dirt", "skygear_dust", "red_sand", "soul_sand", "skygear_crushed_deepslate", "skygear_crushed_netherrack", "skygear_crushed_blackstone", "skygear_crushed_end_stone"}
	states := SieveStates()[SieveLookState]
	base, extras := sieveExtras()
	if len(states) != 487 || len(extras) != 486 {
		t.Fatal("sieve state count changed")
	}
	for _, kind := range []string{KindSieve, KindAutoSieve, KindMagicSieve} {
		perms := sievePermutations(kind)
		if len(perms) != 486 {
			t.Fatal(kind, len(perms))
		}
		idx := 0
		for m, tier := range tiers {
			for c, load := range loads {
				if m == 0 && c != 0 {
					continue
				}
				for f := 0; f <= 8; f++ {
					if (c == 0 && f != min(m, 1)) || (c > 0 && f == 0) {
						continue
					}
					look := fmt.Sprintf("%03d", (m*11+c)*9+f)
					if states[idx] != look {
						t.Fatal(idx, look, states[idx])
					}
					props, visible := sieveProperties(kind), base.BoneVisibility
					if idx > 0 {
						p := perms[idx-1]
						if p.Condition != "q.block_state('skygear:look') == '"+look+"'" {
							t.Fatal(p.Condition)
						}
						props, visible = p.Properties, extras[p.Condition].BoneVisibility
					}
					if props.Geometry != "geometry.skygear_sieve" || len(visible) != 8 {
						t.Fatal(kind, look)
					}
					for h := 1; h <= 8; h++ {
						if visible[fmt.Sprintf("content_%d", h)] != fmt.Sprint(c != 0 && h == f) {
							t.Fatal(kind, look, h)
						}
					}
					want := map[string]string{"*": "skygear_" + kind, "mesh": "skygear_sieve_nomesh"}
					if m > 0 {
						want["mesh"] = "skygear_sieve_mesh_" + tier
					}
					if c > 0 {
						want["content"] = load
					}
					if len(props.Textures) != len(want) {
						t.Fatal(kind, look)
					}
					for slot, key := range want {
						if !reflect.DeepEqual(props.Textures[slot], customblock.NewMaterial(key, customblock.AlphaTestRenderMethod())) {
							t.Fatal(kind, look, slot, key)
						}
					}
					idx++
				}
			}
		}
		if idx != len(states) {
			t.Fatal(idx)
		}
	}
}
