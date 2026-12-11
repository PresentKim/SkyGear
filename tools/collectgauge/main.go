// Command collectgauge draws the gauge of the essence collector's window
// (machine.CollectGauge): a glass arrow, outlined like the Ore UI windows,
// that fills with the collector's purple essence from the monster's side
// over the collector's hand-out cycle while sparks of essence drift towards
// the tip; the frame after a hand-out lights the arrow's head, and a collector
// with no monster shows the empty grey glass. One picture per step:
// textures/items/collect_<step>.png and collect_off.png.
//
//	go run ./tools/collectgauge [assets/resourcepack/skygear]
package main

import (
	"fmt"
	"image"
	"image/color"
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
)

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

func main() {
	pack := "assets/resourcepack/skygear"
	if len(os.Args) > 1 {
		pack = os.Args[1]
	}
	dir := filepath.Join(pack, "textures", "items")
	for step := range machine.CollectSteps {
		imgio.Save(filepath.Join(dir, fmt.Sprintf("collect_%d.png", step)), frame(step))
	}
	imgio.Save(filepath.Join(dir, "collect_off.png"), frame(-1))
}
