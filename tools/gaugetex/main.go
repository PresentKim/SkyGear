// Command gaugetex draws the progress gauges of the machine windows as glass
// shapes outlined like the Ore UI windows (a #1E1E1F outline, a dark glass
// inside with a lit top line), one picture per step in textures/items.
// progress_<0..10> is the arrow of machines that turn an input into an output
// (machine.ProgressArrow), filled with white from the input side.
// cycle_<0..10> is the ring of machines that work in a cycle without an input
// (machine.CycleGauge), filled clockwise from the top. collect_<step> and
// collect_off are the essence collector's arrow (machine.CollectGauge), which
// fills with the collector's purple essence over its hand-out cycle while
// sparks drift towards the tip, lights its head the step after a hand-out and
// is empty grey glass while the collector has no monster. fuel_<0..10> is the
// generator's lightning bolt (machine.FuelGauge), which empties from the top
// with the fuel left.
//
//	go run ./tools/gaugetex [assets/resourcepack/skygear]
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"

	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/tools/internal/imgio"
)

func hex(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

var (
	outline   = hex(0x1E1E1F)
	glass     = hex(0x342C3C)
	glassLit  = hex(0x544668)
	deep      = hex(0x4E1A63)
	body      = hex(0x7A2E9C)
	upper     = hex(0xA64FD1)
	bright    = hex(0xD58BF5)
	white     = hex(0xF6E0FF)
	offGlass  = hex(0x3A3B3C)
	offLit    = hex(0x505152)
	offBorder = hex(0x1E1E1F)

	// The white of the arrows and rings, dark to bright.
	whiteDeep   = hex(0x8E9192)
	whiteBody   = hex(0xC9CBCC)
	whiteUpper  = hex(0xF2F3F3)
	whiteBright = hex(0xFFFFFF)

	// The gold of the generator's bolt, dark to bright.
	boltRamp = [4]color.NRGBA{hex(0xC47A12), hex(0xF2B42A), hex(0xFFDD55), hex(0xFFF6C2)}
)

// glassShape draws the shape in (outline, then a lit top and left line and
// the glass) and fills its inside where full is set, shaded from a lit top
// and left to a dark bottom and right.
func glassShape(in func(x, y int) bool, full func(x, y int) bool) *image.NRGBA {
	return glassRamp(in, full, [4]color.NRGBA{whiteDeep, whiteBody, whiteUpper, whiteBright})
}

// glassRamp is glassShape filled with ramp, dark to bright.
func glassRamp(in func(x, y int) bool, full func(x, y int) bool, ramp [4]color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	at := func(x, y int) bool { return x >= 0 && x < 16 && y >= 0 && y < 16 && in(x, y) }
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			switch {
			case !at(x, y):
			case !at(x-1, y) || !at(x+1, y) || !at(x, y-1) || !at(x, y+1):
				img.SetNRGBA(x, y, outline)
			case full(x, y):
				c := ramp[1]
				if !at(x, y-2) || !at(x-2, y) {
					c = ramp[2]
				}
				if !at(x, y+2) || !at(x+2, y) {
					c = ramp[0]
				}
				img.SetNRGBA(x, y, c)
			case !at(x, y-2):
				img.SetNRGBA(x, y, offLit)
			default:
				img.SetNRGBA(x, y, offGlass)
			}
		}
	}
	return img
}

// arrow is step tenths of the progress arrow: the collector's arrow filled
// with white column by column, its front a bright edge.
func arrow(step int) *image.NRGBA {
	fill := float64(lastCol-firstCol+1) * float64(step) / 10
	full := int(fill)
	img := glassShape(inArrow, func(x, _ int) bool { return x < firstCol+full })
	if front := firstCol + full; front <= lastCol && fill-float64(full) >= 0.34 {
		top, bottom := span(front)
		for y := top; y <= bottom; y++ {
			img.SetNRGBA(front, y, whiteBright)
		}
	}
	return img
}

// inRing is a ring a little over four pixels wide round the middle.
func inRing(x, y int) bool {
	d := math.Hypot(float64(x)-7.5, float64(y)-7.5)
	return d >= 2.9 && d <= 7.6
}

// ring is step tenths of the cycle ring, filled clockwise from the top.
func ring(step int) *image.NRGBA {
	return glassShape(inRing, func(x, y int) bool {
		a := math.Atan2(float64(x)-7.5, 7.5-float64(y)) * 180 / math.Pi
		if a < 0 {
			a += 360
		}
		return a < float64(step)*36
	})
}

// inArrow is the arrow's shape: a shaft six pixels high and a head that
// narrows to a two pixel tip, the size of the other machines' arrows.
func inArrow(x, y int) bool {
	if x < 0 || x > 14 || y < 0 || y > 15 {
		return false
	}
	if x < 8 {
		return y >= 5 && y <= 10
	}
	h := 7 - (x - 8) // half height of the head's column
	return y >= 8-h && y <= 7+h
}

func edge(x, y int) bool {
	return inArrow(x, y) && !(inArrow(x-1, y) && inArrow(x+1, y) && inArrow(x, y-1) && inArrow(x, y+1))
}

// top and bottom are the first and last inside rows of column x.
func span(x int) (top, bottom int) {
	top, bottom = -1, -1
	for y := 0; y < 16; y++ {
		if inArrow(x, y) && !edge(x, y) {
			if top < 0 {
				top = y
			}
			bottom = y
		}
	}
	return
}

const firstCol, lastCol = 1, 13

// frame draws step (0 to machine.CollectSteps-1) of the cycle, or the idle
// arrow when step is negative.
func frame(step int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	off := step < 0
	// The glass: outline, a dark inside and a lit top and left line.
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			switch {
			case !inArrow(x, y):
			case edge(x, y):
				if off {
					img.SetNRGBA(x, y, offBorder)
				} else {
					img.SetNRGBA(x, y, outline)
				}
			case edge(x, y-1) || edge(x-1, y) && x < 8:
				if off {
					img.SetNRGBA(x, y, offLit)
				} else {
					img.SetNRGBA(x, y, glassLit)
				}
			default:
				if off {
					img.SetNRGBA(x, y, offGlass)
				} else {
					img.SetNRGBA(x, y, glass)
				}
			}
		}
	}
	if off {
		return img
	}
	cols := lastCol - firstCol + 1
	// The essence: step 0 is the second after a hand-out, the last step the
	// second before the next one, full.
	fill := float64(step+1) / float64(machine.CollectSteps) * float64(cols)
	full := int(fill)
	part := fill - float64(full)
	for x := firstCol; x < firstCol+full; x++ {
		top, bottom := span(x)
		for y := top; y <= bottom; y++ {
			c := body
			switch {
			case y == top:
				c = upper
			case y == bottom:
				c = deep
			}
			img.SetNRGBA(x, y, c)
		}
	}
	front := firstCol + full
	if front <= lastCol && part >= 0.34 {
		// The front: a bright edge, its top pixel flickering.
		top, bottom := span(front)
		for y := top; y <= bottom; y++ {
			img.SetNRGBA(front, y, bright)
		}
		if step%2 == 1 {
			img.SetNRGBA(front, top, white)
		}
		front++
	}
	// The surface of the filled part shimmers: one lit pixel that walks
	// along the top line.
	if full > 1 {
		x := firstCol + (step*3)%full
		top, _ := span(x)
		img.SetNRGBA(x, top, bright)
	}
	// Sparks drift through the empty glass towards the tip.
	if empty := lastCol - front; empty > 1 {
		for i, row := range []int{7, 8} {
			x := front + 1 + (step*2+i*3)%empty
			if top, bottom := span(x); row >= top && row <= bottom {
				img.SetNRGBA(x, row, bright)
			}
		}
	}
	switch step {
	case 0:
		// Just handed out: the head still glows.
		for y := 0; y < 16; y++ {
			for x := 9; x < 16; x++ {
				if edge(x, y) {
					img.SetNRGBA(x, y, upper)
				}
			}
		}
		img.SetNRGBA(14, 7, white)
		img.SetNRGBA(14, 8, white)
	case machine.CollectSteps - 1:
		// Full: a glint on the glass.
		for _, p := range [][2]int{{3, 6}, {4, 6}, {9, 4}, {10, 5}} {
			img.SetNRGBA(p[0], p[1], white)
		}
	}
	return img
}

// boltArt is the generator's lightning bolt, thick enough that its tip still
// shows a tenth of the fuel.
var boltArt = [16]string{
	".........######.",
	"........######..",
	".......######...",
	"......######....",
	".....######.....",
	"....############",
	"...############.",
	"..############..",
	".......######...",
	"......######....",
	".....######.....",
	"....######......",
	"...#####........",
	"..#####.........",
	"..####..........",
	"..###...........",
}

func inBolt(x, y int) bool { return boltArt[y][x] == '#' }

// bolt is the generator's bolt with step tenths of its inside rows filled
// from the bottom, the top line of the fuel bright.
func bolt(step int) *image.NRGBA {
	inside := func(x, y int) bool {
		return x > 0 && x < 15 && y > 0 && y < 15 && inBolt(x, y) && inBolt(x-1, y) && inBolt(x+1, y) && inBolt(x, y-1) && inBolt(x, y+1)
	}
	var rows []int
	for y := range 16 {
		for x := range 16 {
			if inside(x, y) {
				rows = append(rows, y)
				break
			}
		}
	}
	level := rows[len(rows)-1] + 1 - (len(rows)*step+5)/10
	img := glassRamp(inBolt, func(_, y int) bool { return y >= level }, boltRamp)
	if step > 0 && step < 10 {
		for x := range 16 {
			if inside(x, level) {
				img.SetNRGBA(x, level, boltRamp[3])
			}
		}
	}
	return img
}

func main() {
	pack := "assets/resourcepack/skygear"
	if len(os.Args) > 1 {
		pack = os.Args[1]
	}
	dir := filepath.Join(pack, "textures", "items")
	for step := range machine.ProgressSteps {
		imgio.Save(filepath.Join(dir, fmt.Sprintf("progress_%d.png", step)), arrow(step))
		imgio.Save(filepath.Join(dir, fmt.Sprintf("cycle_%d.png", step)), ring(step))
		imgio.Save(filepath.Join(dir, fmt.Sprintf("fuel_%d.png", step)), bolt(step))
	}
	for step := range machine.CollectSteps {
		imgio.Save(filepath.Join(dir, fmt.Sprintf("collect_%d.png", step)), frame(step))
	}
	imgio.Save(filepath.Join(dir, "collect_off.png"), frame(-1))
}
