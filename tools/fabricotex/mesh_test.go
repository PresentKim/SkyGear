package main

import (
	"image"
	"path/filepath"
	"testing"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

// A missing texel on a strand is a visible hole in the installed mesh.
func TestMeshArtwork(t *testing.T) {
	dir := "../../assets/resourcepack/skygear/textures"
	diamond := imgio.Load(filepath.Join(dir, "items", "mesh_diamond.png"))
	for _, tier := range []string{"string", "flint", "iron", "gold", "diamond", "netherite"} {
		t.Run(tier, func(t *testing.T) {
			icon := imgio.Load(filepath.Join(dir, "items", "mesh_"+tier+".png"))
			tile := imgio.Load(filepath.Join(dir, "blocks", "sieve_mesh_"+tier+".png"))
			if icon.Bounds() != image.Rect(0, 0, 16, 16) || tile.Bounds() != icon.Bounds() {
				t.Fatal("expected two 16x16 sprites")
			}
			colors := map[[3]uint32]bool{}
			edge := false
			for y := range 16 {
				for x := range 16 {
					r, g, b, a := tile.At(x, y).RGBA()
					i, j, k, l := icon.At(x, y).RGBA()
					_, _, _, reference := diamond.At(x, y).RGBA()
					if l != reference {
						t.Fatalf("diamond outline mismatch at %d,%d", x, y)
					}
					rod := x > 0 && x < 15 && y > 0 && y < 15 && (x%3 == 0 || y%3 == 0)
					if rod {
						if a != 65535 || l != a || r != i || g != j || b != k {
							t.Fatalf("broken weave at %d,%d", x, y)
						}
						colors[[3]uint32{r, g, b}] = true
					} else if a != 0 {
						t.Fatalf("unexpected opaque pixel at %d,%d", x, y)
					} else if l != 0 {
						edge = true
					}
				}
			}
			if !edge || len(colors) < 5 {
				t.Fatal("missing inventory trim or material shading")
			}
		})
	}
}

func TestFlatSieveMesh(t *testing.T) {
	m := meshPlane()
	if m.Size != [3]float64{14, 0, 14} || m.Origin != [3]float64{-7, 9.98, -7} || len(m.UV) != 2 {
		t.Fatal(m)
	}
	top, bottom := m.UV["up"], m.UV["down"]
	if top.Material != "mesh" || bottom.Material != "mesh" || top.UV != [2]float64{1, 1} || top.Size != [2]float64{14, 14} || bottom.UV != [2]float64{1, 15} || bottom.Size != [2]float64{14, -14} {
		t.Fatal(m.UV)
	}
	for i := 1; i <= sieveStages; i++ {
		if contentCube(i).Origin[1] <= m.Origin[1] {
			t.Fatal("overlapping mesh and content", i)
		}
	}
}
