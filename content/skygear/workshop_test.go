package skygear

import (
	"fmt"
	"testing"

	"github.com/presentkim/skygear/content/skygear/machine"
)

func TestWorkshopLooks(t *testing.T) {
	for _, tc := range []struct {
		kind   string
		states int
		front  bool
	}{
		{machine.KindCrusher, 8, true}, {machine.KindWasher, 8, true}, {machine.KindCrafter, 8, true},
		{machine.KindSimulator, 8, true}, {machine.KindFeller, 8, false}, {machine.KindGenerator, 8, false},
		{machine.KindLavaGenerator, 8, false}, {machine.KindSolarGenerator, 8, false}, {machine.KindHydroGenerator, 8, false},
		{machine.KindEnergyCell, 4, false}, {machine.KindTinker, 1, false}, {machine.KindTank, 1, false},
		{machine.KindRelicTable, 1, false}, {machine.KindCollector, 1, false},
	} {
		m := machine.Machine{Kind: tc.kind}
		permutations := m.Permutations()
		if len(permutations)+1 != tc.states {
			t.Fatalf("%s: got %d looks, want %d", tc.kind, len(permutations)+1, tc.states)
		}
		for i := 0; i < tc.states; i++ {
			props := m.Properties()
			if i > 0 {
				props = permutations[i-1].Properties
			}
			if props.Cube || props.Geometry != "geometry.skygear_"+tc.kind {
				t.Errorf("%s state %d geometry %q", tc.kind, i, props.Geometry)
			}
			tier, on := i, false
			if tc.states == 8 {
				tier, on = i/2, i%2 == 1
			}
			suffix := ""
			if tier > 0 {
				suffix = fmt.Sprintf("_t%d", tier)
			}
			faces := map[string]string{"wall": "side", "lid": "up", "base": "down"}
			if tc.front {
				faces["front"], faces["rear"] = "front", "back"
				if on {
					faces["front"] = "front_on"
				}
			} else if on {
				faces["wall"] = "side_on"
			}
			for slot, face := range faces {
				mat, ok := props.Textures[slot]
				if !ok || mat.Encode()["texture"] != "skygear_"+tc.kind+"_"+face+suffix {
					t.Errorf("%s state %d material %s", tc.kind, i, slot)
				}
			}
		}
	}
}

func TestWorkshopHeldItems(t *testing.T) {
	var atlas packAtlas
	readPackJSON(t, "textures/item_texture.json", &atlas)
	for _, k := range []string{"relic_spin_blade", "relic_crossbow", "relic_flame_ring", "relic_lightning_staff", "relic_frost_boomerang", "relic_life_charm", "relic_wind_boots", "relic_magnet_ring", "relic_hourglass_charm", "relic_magnifier", "relic_regen_necklace", "fairy_board", "dimension_stone"} {
		var a struct {
			Attachable struct {
				Description struct {
					Identifier                     string
					Geometry, Textures, Animations map[string]string
					Scripts                        struct{ Animate []string }
				}
			} `json:"minecraft:attachable"`
		}
		readPackJSON(t, "attachables/"+k+".json", &a)
		d := a.Attachable.Description
		if d.Identifier != "skygear:"+k || d.Geometry["default"] != "geometry.skygear_"+k || !packFileExists(d.Textures["default"]+".png") || atlas.TextureData[d.Identifier].Textures != "textures/items/"+k {
			t.Fatalf("%s: item, model and textures must match", k)
		}
		var geo struct {
			Models []struct {
				Description struct{ Identifier string }
				Bones       []struct{ Name, Binding string }
			} `json:"minecraft:geometry"`
		}
		readPackJSON(t, "models/entity/"+k+".geo.json", &geo)
		if len(geo.Models) != 1 || geo.Models[0].Description.Identifier != d.Geometry["default"] || len(geo.Models[0].Bones) < 2 || geo.Models[0].Bones[0].Binding != "q.item_slot_to_bone_name(c.item_slot)" {
			t.Fatalf("%s: missing hand binding", k)
		}
		var poses struct {
			Animations map[string]struct{ Bones map[string]any }
		}
		readPackJSON(t, "animations/"+k+".animation.json", &poses)
		if len(d.Scripts.Animate) != 1 || poses.Animations[d.Animations[d.Scripts.Animate[0]]].Bones[geo.Models[0].Bones[0].Name] == nil {
			t.Errorf("%s: missing hold pose", k)
		}
	}
}
