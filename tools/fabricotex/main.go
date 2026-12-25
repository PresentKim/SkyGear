// Command fabricotex builds the sieve and mesh visuals of the pack from Ex
// Nihilo Fabrico (https://github.com/SirLyle/ExNihiloFabrico, MIT, see
// third_party/licenses/ExNihiloFabrico-MIT.txt):
//
//   - models/blocks/sieve.geo.json: SkyGear frames and a flat mesh (bone
//     root) and a content cube per fill height (bones content_1 to
//     content_8), as geometry.skygear_sieve with material instances "*",
//     "mesh" and "content". Every sieve kind uses it and shows the content
//     of its fill with bone_visibility (content/skygear/machine/sieve.go).
//   - textures/blocks/sieve_mesh*.png and textures/items/mesh_*.png:
//     original SkyGear pixel art with a shared weave and item-only edges.
//
// Use -local in place of the clone to rebuild from the pinned rod coordinates.
//
//	git clone --depth 1 -b 1.14.4-Fabric https://github.com/SirLyle/ExNihiloFabrico <dir>
//	go run ./tools/fabricotex <dir> assets/resourcepack/skygear
package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
)

const assets = "src/main/resources/assets/exnihilofabrico"

func rgb(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

// sieveStages is the number of content heights (sieve.go).
const sieveStages = 8

type element struct {
	From [3]float64 `json:"from"`
	To   [3]float64 `json:"to"`
}

func loadModel(path string) []element {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var m struct {
		Elements []element `json:"elements"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		panic(fmt.Errorf("%s: %w", path, err))
	}
	return m.Elements
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: fabricotex fabrico-clone pack-dir")
		os.Exit(2)
	}
	src, pack := os.Args[1], os.Args[2]
	var rods []element
	if src == "-local" {
		for _, p := range []float64{3, 6, 9, 12} {
			rods = append(rods, element{From: [3]float64{p, 9.5, .5}, To: [3]float64{p + 1, 10.5, 15.5}})
		}
		for _, p := range []float64{3, 6, 9, 12} {
			rods = append(rods, element{From: [3]float64{.5, 9.5, p}, To: [3]float64{15.5, 10.5, p + 1}})
		}
	} else {
		rods = loadModel(filepath.Join(src, assets, "models/item/mesh.json"))
	}
	writeFrames(pack)
	writeTextures(pack, rods)
	writeGeometry(pack)
}

// along tells a rod along z (true) from one along x.
func along(e element) bool { return e.To[2]-e.From[2] > e.To[0]-e.From[0] }

// rodPixel is the pixel column (rod along z) or row (along x) of a rod.
func rodPixel(e element) int {
	if along(e) {
		return int(e.From[0])
	}
	return int(e.From[2])
}

// rodSpan is the pixel range a rod covers lengthwise, rounded inward.
func rodSpan(e element) (int, int) {
	i := 0
	if along(e) {
		i = 2
	}
	return int(math.Ceil(e.From[i])), int(math.Floor(e.To[i])) - 1
}

type face struct {
	UV       [2]float64 `json:"uv"`
	Size     [2]float64 `json:"uv_size"`
	Material string     `json:"material_instance,omitempty"`
}

type cubeJSON struct {
	Origin [3]float64      `json:"origin"`
	Size   [3]float64      `json:"size"`
	UV     map[string]face `json:"uv"`
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }

// cube converts a Java element (0..16, x east, z south) to a Bedrock cube
// (origin -8..8). The model is symmetric in x, so the mirrored x axis of
// Bedrock needs no flip. faces lists the faces drawn; uv gives each its UV.
func cube(from, to [3]float64, faces []string, uv func(f string) face) cubeJSON {
	c := cubeJSON{
		Origin: [3]float64{round(from[0] - 8), round(from[1]), round(from[2] - 8)},
		Size:   [3]float64{round(to[0] - from[0]), round(to[1] - from[1]), round(to[2] - from[2])},
		UV:     map[string]face{},
	}
	for _, f := range faces {
		c.UV[f] = uv(f)
	}
	return c
}

// autoUV is the UV Java derives from the element position when a face has
// none: the face's own rectangle of the 16×16 texture.
func autoUV(from, to [3]float64) func(string) face {
	return func(f string) face {
		var u, v, w, h float64
		switch f {
		case "up", "down":
			u, v, w, h = from[0], from[2], to[0]-from[0], to[2]-from[2]
		case "north", "south":
			u, v, w, h = from[0], 16-to[1], to[0]-from[0], to[1]-from[1]
		default:
			u, v, w, h = from[2], 16-to[1], to[2]-from[2], to[1]-from[1]
		}
		return face{UV: [2]float64{round(u), round(v)}, Size: [2]float64{round(w), round(h)}}
	}
}

// meshPlane spans the opening just below the load at Y=10. Reverse V
// underneath so the two faces show the same knots at the same positions.
func meshPlane() cubeJSON {
	return cubeJSON{
		Origin: [3]float64{-7, 9.98, -7},
		Size:   [3]float64{14, 0, 14},
		UV: map[string]face{
			"up":   {UV: [2]float64{1, 1}, Size: [2]float64{14, 14}, Material: "mesh"},
			"down": {UV: [2]float64{1, 15}, Size: [2]float64{14, -14}, Material: "mesh"},
		},
	}
}

// contentCube is the block on the mesh at a fill (1 nearly sifted, 8 fresh):
// Fabrico draws it from the mesh (y 10) up 6 pixels when fresh down to 1, 14
// pixels wide; it is inset 0.1 pixel from the frame rails against z-fighting.
func contentCube(fill int) cubeJSON {
	h := 1 + 5*float64(fill-1)/float64(sieveStages-1)
	from := [3]float64{1.1, 10, 1.1}
	to := [3]float64{14.9, 10 + h, 14.9}
	c := cube(from, to, []string{"down", "east", "north", "south", "up", "west"}, autoUV(from, to))
	for k, f := range c.UV {
		f.Material = "content"
		c.UV[k] = f
	}
	return c
}

func writeGeometry(pack string) {
	root := append(frameCubes(), meshPlane())
	bones := []any{map[string]any{"name": "root", "pivot": []float64{0, 0, 0}, "cubes": root}}
	for fill := 1; fill <= sieveStages; fill++ {
		bones = append(bones, map[string]any{"name": fmt.Sprintf("content_%d", fill), "pivot": []float64{0, 0, 0}, "cubes": []cubeJSON{contentCube(fill)}})
	}
	geos := []any{map[string]any{
		"description": map[string]any{
			"identifier":            "geometry.skygear_sieve",
			"texture_width":         16,
			"texture_height":        16,
			"visible_bounds_width":  2,
			"visible_bounds_height": 2,
			"visible_bounds_offset": []float64{0, 0.5, 0},
		},
		"bones": bones,
	}}
	doc := map[string]any{"format_version": "1.12.0", "minecraft:geometry": geos}
	enc, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "models/blocks/sieve.geo.json"), append(enc, '\n'), 0o644); err != nil {
		panic(err)
	}
}
