// Command conduitgeo writes the conduit models of the pack: the connector
// plate entity geometry ("conduit_plate"), the item-block icons (the core, 9
// pixels inside an invisible 16 pixel cube so the client's scale-to-fit draws
// it at 9/16) and the block geometries of the conduit bundles.
//
// Like EnderIO's, a conduit is a 3×3×3 core with a 2×2 arm per side, each a
// bone the block's bone_visibility switches. Each kind has its own lane,
// offset on every axis (network -6, energy -3, items 0, fluids +3 pixels), so
// kinds never overlap from any view.
//
// Entity models are mirrored in z against the world (flipZ), block models in
// x. Textures are 64×64 sheets from tools/conduittex: arm strip (16×52) left,
// core face (16×16) beside it, turned strip (32×10) below.
//
//	go run ./tools/conduitgeo assets/resourcepack/skygear/models/entity/conduit_plate.geo.json assets/resourcepack/skygear/models/blocks/conduit_icon.geo.json assets/resourcepack/skygear/models/blocks/conduit_bundle.geo.json
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	coreHalf = 1.5 // the core is 3 pixels
	armHalf  = 1.0 // an arm is 2 pixels
	iconHalf = 4.5 // the core of the item block is 9 pixels
	flipZ    = true
)

type bounds struct{ min, max [3]float64 }

// lanes are the shifts of the kinds in pixels (x, y, z).
var kinds = []struct {
	name  string
	shift [3]float64
}{
	{"energy", [3]float64{-3, -3, -3}},
	{"item", [3]float64{0, 0, 0}},
	{"fluid", [3]float64{3, 3, 3}},
	// the network lane sits past energy, in the corner: every other shift on
	// the diagonal would share an axis with a lane already there
	{"net", [3]float64{-6, -6, -6}},
}

// directions of the arms in the order of the game's bit set (down, up,
// north, south, west, east): the axis and whether it is the low end.
var directions = []struct {
	name string
	axis int
	low  bool
}{
	{"down", 1, true}, {"up", 1, false},
	{"north", 2, true}, {"south", 2, false},
	{"west", 0, true}, {"east", 0, false},
}

func uv(x, y, w, h float64) map[string]any {
	return map[string]any{"uv": []float64{x, y}, "uv_size": []float64{w, h}}
}

// cube makes a model cube from a box in world pixels relative to the block
// (x and z -8..8 around its centre, y 0..16). faces are the uvs by face.
func cube(b bounds, faces map[string]any, flip bool) map[string]any {
	min, max := b.min, b.max
	if flip && flipZ {
		min[2], max[2] = -b.max[2], -b.min[2]
	}
	return map[string]any{
		"origin": []float64{min[0], min[1], min[2]},
		"size":   []float64{max[0] - min[0], max[1] - min[1], max[2] - min[2]},
		"uv":     faces,
	}
}

func coreFaces() map[string]any {
	f := uv(16, 0, 16, 16)
	return map[string]any{"down": f, "up": f, "north": f, "south": f, "east": f, "west": f}
}

// armFaces: the strip runs lengthways on every long face, the tall strip where
// a face's v runs along the arm (every side of an arm along y, the top and
// bottom of an arm along z), the turned strip where its u does (an arm along
// x, the sides of an arm along z); the ends show the core face.
func armFaces(axis int) map[string]any {
	tall, flat, end := uv(0, 0, 16, 52), uv(0, 52, 32, 10), uv(16, 0, 16, 16)
	switch axis {
	case 0:
		return map[string]any{"north": flat, "south": flat, "up": flat, "down": flat, "east": end, "west": end}
	case 1:
		return map[string]any{"north": tall, "south": tall, "east": tall, "west": tall, "up": end, "down": end}
	}
	return map[string]any{"east": flat, "west": flat, "up": tall, "down": tall, "north": end, "south": end}
}

func description(identifier string) map[string]any {
	return map[string]any{
		"identifier":            identifier,
		"texture_width":         64,
		"texture_height":        64,
		"visible_bounds_width":  2,
		"visible_bounds_height": 2,
		"visible_bounds_offset": []float64{0, 0.5, 0},
	}
}

func cubeAround(c [3]float64, half float64) bounds {
	return bounds{
		[3]float64{c[0] - half, c[1] - half, c[2] - half},
		[3]float64{c[0] + half, c[1] + half, c[2] + half},
	}
}

// iconGeometry is the item block of a kind: its core in an invisible frame (one
// transparent texel of the sheet on a full cube).
func iconGeometry(name string) map[string]any {
	clear := uv(60, 60, 1, 1)
	frame := map[string]any{"name": "frame", "pivot": []float64{0, 0, 0}, "cubes": []any{map[string]any{
		"origin": []float64{-8, 0, -8}, "size": []float64{16, 16, 16},
		"uv": map[string]any{"north": clear, "south": clear, "east": clear, "west": clear, "up": clear, "down": clear},
	}}}
	core := map[string]any{
		"name": "core", "pivot": []float64{0, 0, 0},
		"cubes": []any{cube(cubeAround([3]float64{0, 8, 0}, iconHalf), coreFaces(), false)},
	}
	return map[string]any{"description": description("geometry.skygear.conduit_icon_" + name), "bones": []any{frame, core}}
}

// blockCube is cube for the block geometry, whose x axis is mirrored against
// the world's (tools/netgeo).
func blockCube(b bounds, faces map[string]any) map[string]any {
	b.min[0], b.max[0] = -b.max[0], -b.min[0]
	return cube(b, faces, false)
}

// withMaterial names the material instance of every face of the cube.
func withMaterial(c map[string]any, material string) map[string]any {
	faces := c["uv"].(map[string]any)
	for side, f := range faces {
		g := map[string]any{"material_instance": material}
		for k, v := range f.(map[string]any) {
			g[k] = v
		}
		faces[side] = g
	}
	return c
}

// laneBones are the bones of a kind in its lane: <kind>_core and an arm from
// the core to the edge of the block for each direction, <kind>_<direction>,
// every face drawn with the material instance named after the kind.
func laneBones(kind int) []any {
	k := kinds[kind]
	c := [3]float64{k.shift[0], 8 + k.shift[1], k.shift[2]}
	core := cubeAround(c, coreHalf)
	bone := func(name string, b bounds, faces map[string]any) map[string]any {
		return map[string]any{"name": k.name + "_" + name, "pivot": []float64{0, 0, 0}, "cubes": []any{withMaterial(blockCube(b, faces), k.name)}}
	}
	out := []any{bone("core", core, coreFaces())}
	for _, d := range directions {
		arm := cubeAround(c, armHalf)
		lo, hi := -8.0, 8.0
		if d.axis == 1 {
			lo, hi = 0, 16
		}
		if d.low {
			arm.min[d.axis], arm.max[d.axis] = lo, core.min[d.axis]
		} else {
			arm.min[d.axis], arm.max[d.axis] = core.max[d.axis], hi
		}
		out = append(out, bone(d.name, arm, armFaces(d.axis)))
	}
	return out
}

// bundleGeometries are the block geometries of the two conduit bundle blocks,
// geometry.skygear.conduit_<a>_<b> with the bones of the kinds a and b: energy
// and item, fluid and net (content/skygear/conduit/bundlestate.go).
func bundleGeometries() []any {
	var out []any
	for _, p := range [][2]int{{0, 1}, {2, 3}} {
		id := fmt.Sprintf("geometry.skygear.conduit_%s_%s", kinds[p[0]].name, kinds[p[1]].name)
		out = append(out, map[string]any{"description": description(id), "bones": append(laneBones(p[0]), laneBones(p[1])...)})
	}
	return out
}

// plateGeometry makes the item conduit connector, like EnderIO's: a 4×4
// collar behind the arm's end with the in and out arrows side by side on all
// four side faces. Each part is a bone per side (collar_item_<side>,
// in_<side>, out_<side>). Arrows use the texture at (0, 0), or the turned one
// at (32, 0) where they run along a face's u axis.
func plateGeometry() map[string]any {
	var bones []any
	// the two cross axes (u, v) of a side by its axis: where u and v point
	cross := map[int][2]int{0: {2, 1}, 1: {0, 2}, 2: {0, 1}}
	for _, d := range directions {
		sign := 1.0
		if d.low {
			sign = -1
		}
		axes := cross[d.axis]
		// box makes a world box whose depth runs from t0 to t1 (pixels from the
		// middle of the block towards the side) and which covers u0..u1, v0..v1.
		box := func(t0, t1, u0, u1, v0, v1 float64) bounds {
			var b bounds
			lo, hi := t0*sign, t1*sign
			if lo > hi {
				lo, hi = hi, lo
			}
			b.min[d.axis], b.max[d.axis] = lo, hi
			b.min[axes[0]], b.max[axes[0]] = u0, u1
			b.min[axes[1]], b.max[axes[1]] = v0, v1
			b.min[1] += 8
			b.max[1] += 8
			return b
		}
		bones = append(bones, map[string]any{
			"name": "collar_item_" + d.name, "pivot": []float64{0, 0, 0},
			"cubes": []any{cube(box(4.5, 7.5, -2, 2, -2, 2), coreFaces(), true)},
		})
		collar := box(4.5, 7.5, -2, 2, -2, 2)
		var in, out []any
		for _, lat := range lateralFaces(d.axis) {
			in = append(in, arrowQuad(d.axis, sign, lat, true, collar))
			out = append(out, arrowQuad(d.axis, sign, lat, false, collar))
		}
		for _, a := range []struct {
			name  string
			cubes []any
		}{{"in_", in}, {"out_", out}} {
			bones = append(bones, map[string]any{"name": a.name + d.name, "pivot": []float64{0, 0, 0}, "cubes": a.cubes})
		}
	}
	return map[string]any{
		"description": map[string]any{
			"identifier": "geometry.skygear.conduit_plate", "texture_width": 64, "texture_height": 64,
			"visible_bounds_width": 2, "visible_bounds_height": 2, "visible_bounds_offset": []float64{0, 0.5, 0},
		},
		"bones": bones,
	}
}

// lateral is a side face of a collar that carries arrows: the axis its normal
// runs along (0 x, 1 y, 2 z) and whether it points the positive way.
type lateral struct {
	axis     int
	positive bool
}

// lateralFaces are the four faces of the collar of an arm along axis that are
// not its ends.
func lateralFaces(axis int) []lateral {
	var out []lateral
	for a := range 3 {
		if a != axis {
			out = append(out, lateral{a, true}, lateral{a, false})
		}
	}
	return out
}

// faceName is the model face name of the face of a world axis: the model is
// mirrored in z, so the world +z face is the model's north.
func faceName(axis int, positive bool) string {
	switch {
	case axis == 0 && positive:
		return "east"
	case axis == 0:
		return "west"
	case axis == 1 && positive:
		return "up"
	case axis == 1:
		return "down"
	case axis == 2 && positive:
		return "north"
	}
	return "south"
}

// faceAxes are the world axes and signs the u and v of a face's texture run
// along (u to the right, v down as the texture is read): on the side faces v
// runs down and u along -x (north), +x (south), +z (east) or -z (west); on the up
// and down faces u runs along +x and v along the model's +z (up) or -z (down),
// which is the world's -z or +z.
func faceAxes(name string) (uAxis int, uSign float64, vAxis int, vSign float64) {
	switch name {
	case "north":
		return 0, -1, 1, -1
	case "south":
		return 0, 1, 1, -1
	case "east":
		return 2, 1, 1, -1
	case "west":
		return 2, -1, 1, -1
	case "up":
		return 0, 1, 2, -1
	}
	return 0, 1, 2, 1
}

// arrowQuad makes the cube of one arrow on face lat of the collar (a box in world
// pixels) of an arm along axis towards sign: the in arrow (pointing towards the
// block) on the lower half of the face, the out arrow (away from it) on the
// other.
func arrowQuad(axis int, sign float64, lat lateral, in bool, collar bounds) map[string]any {
	const (
		proud = 0.08 // how far the quad stands off the collar
		half  = 0.9  // half of the width of an arrow
	)
	// the other lateral axis, along which the two arrows sit side by side
	across := 3 - axis - lat.axis
	mid := func(a int) float64 { return (collar.min[a] + collar.max[a]) / 2 }
	q := collar
	q.min[axis], q.max[axis] = mid(axis)-1.5, mid(axis)+1.5
	side := -1.0
	if !in {
		side = 1
	}
	q.min[across], q.max[across] = mid(across)+side*1.0-half, mid(across)+side*1.0+half
	// the quad is a thin box sunk into the collar, so that its inner face is
	// hidden inside it instead of sharing the collar's plane
	const sunk = 0.5
	if lat.positive {
		q.min[lat.axis], q.max[lat.axis] = collar.max[lat.axis]-sunk, collar.max[lat.axis]+proud
	} else {
		q.min[lat.axis], q.max[lat.axis] = collar.min[lat.axis]-proud, collar.min[lat.axis]+sunk
	}
	name := faceName(lat.axis, lat.positive)
	uAxis, uSign, vAxis, vSign := faceAxes(name)
	// the arrow has to point towards the block (in) or away from it (out)
	want := sign
	if !in {
		want = -sign
	}
	// The client flips the arrows on arms along y and on the up and down faces
	// of arms along x relative to faceAxes.
	if axis == 1 || (axis == 0 && name != "north" && name != "south") {
		want = -want
	}
	// the arrow at (0, 0) points along +v if it is the in arrow, -v if out; the
	// turned one along +u, -u
	dir := 1.0
	if !in {
		dir = -1
	}
	var face map[string]any
	if axis == vAxis {
		face = arrowUV(false, dir*vSign != want)
	} else if axis == uAxis {
		face = arrowUV(true, dir*uSign != want)
	}
	// both faces along the normal carry the arrow: if the client's mirroring in z
	// swaps which of the two a face name lands on, the outer one still shows it
	opposite := faceName(lat.axis, !lat.positive)
	return cube(q, map[string]any{name: face, opposite: face}, true)
}

// arrowUV is the uv of an arrow: at (0, 0), or the turned one at (32, 0), mirrored
// along its length if flip.
func arrowUV(turned, flip bool) map[string]any {
	x, y, w, h := 0.0, 0.0, 24.0, 24.0
	if turned {
		x = 32
		if flip {
			x, w = x+24, -24
		}
	} else if flip {
		y, h = 24, -24
	}
	return map[string]any{"uv": []float64{x, y}, "uv_size": []float64{w, h}}
}

func write(path string, geos []any) {
	data, _ := json.MarshalIndent(map[string]any{"format_version": "1.12.0", "minecraft:geometry": geos}, "", "  ")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: conduitgeo plate.geo.json icon.geo.json bundle.geo.json")
		os.Exit(2)
	}
	var icons []any
	for _, k := range kinds {
		icons = append(icons, iconGeometry(k.name))
	}
	write(os.Args[1], []any{plateGeometry()})
	write(os.Args[2], icons)
	write(os.Args[3], bundleGeometries())
}
