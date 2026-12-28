package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

// Compare pixels so lossless PNG optimisation remains possible.
func TestPackMaterials(t *testing.T) {
	root := filepath.Join("..", "..", pack)
	dir := filepath.Join(root, "textures", "blocks")
	out := build(root)
	if len(out.layers) == 0 {
		t.Fatal("empty atlas")
	}
	for name, want := range out.files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Error(err)
			continue
		}
		if bytes.Equal(got, want) {
			continue
		}
		if strings.HasSuffix(name, ".png") {
			a, err := png.Decode(bytes.NewReader(got))
			b, _ := png.Decode(bytes.NewReader(want))
			if err == nil && a.Bounds() == b.Bounds() && got[24] == 8 && got[25] == want[25] && bytes.Equal(imgio.NRGBA(a).Pix, imgio.NRGBA(b).Pix) {
				continue
			}
		}
		t.Errorf("stale %s: run go run ./tools/pbrtex", name)
	}
	for _, pattern := range []string{"*.texture_set.json", "*_mer.png", "*_height.png"} {
		paths, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			if _, ok := out.files[filepath.Base(p)]; !ok {
				t.Errorf("orphan PBR layer %s", p)
			}
		}
	}
}

func TestMaterialMasks(t *testing.T) {
	for _, name := range []string{"lead_ore", "tin_ore", "silver_ore", "nickel_ore", "generator_side", "generator_side_on", "energy_cell_side_t3", "plant_ore_gold_1", "fluid_tank_side", "conduit_energy_3", "laboratory_front_on"} {
		src := imgio.NRGBA(imgio.Load(filepath.Join("..", "..", pack, "textures/blocks", name+".png")))
		w := src.Bounds().Dx()
		for frame := 0; frame < src.Bounds().Dy()/w; frame++ {
			var metal, lit, dark, smooth int
			for y := range w {
				for x := range w {
					c := src.NRGBAAt(x, frame*w+y)
					if c.A == 0 {
						continue
					}
					m := material(tier.ReplaceAllString(name, ""), 16*x/w, 16*y/w, c)
					if m[0] > 0 {
						metal++
					}
					if m[1] > 0 {
						lit++
					} else {
						dark++
					}
					if m == glass {
						smooth++
					}
				}
			}
			luminous := strings.HasSuffix(name, "_on") || strings.HasPrefix(name, "energy_cell") || strings.HasPrefix(name, "conduit_energy")
			if (lit > 0) != luminous || dark == 0 || (name == "fluid_tank_side" && smooth == 0) || (strings.HasSuffix(name, "_ore") && (metal == 0 || metal >= dark)) {
				t.Errorf("%s frame %d: metal=%d lit=%d dark=%d glass=%d", name, frame, metal, lit, dark, smooth)
			}
		}
	}
}
