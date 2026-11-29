// Command themetex draws the theme's UI pictures as pixel art, one pixel a UI
// unit (docs/tech/ui-style.md): a charcoal window in a steel frame with
// riveted corners and yellow and black hazard stripes, light grey and dark
// steel raised buttons with a lip, round-knobbed switches and yellow marks.
// The shapes are drawn from rules (rounded corners, circles, mirrored corners)
// so every edge stays even.
// The pictures replace the game's own (textures/ui/<vanilla name>.png) and the
// menu window's (textures/ui/sg) in assets/resourcepack/sgui. Run it from the
// repository root: go run ./tools/themetex
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

const dir = "assets/resourcepack/sgui/textures/ui"

var (
	clear      = color.NRGBA{}
	outline    = color.NRGBA{10, 11, 14, 255}
	windowFill = color.NRGBA{47, 50, 58, 255}
	steelHi    = color.NRGBA{121, 125, 133, 255}
	steel      = color.NRGBA{66, 71, 82, 255}
	steelLo    = color.NRGBA{36, 40, 48, 255}
	steelFace  = color.NRGBA{74, 79, 90, 255}
	steelLit   = color.NRGBA{88, 93, 105, 255}
	steelRim   = color.NRGBA{98, 103, 114, 255}
	recess     = color.NRGBA{30, 32, 38, 255}
	barFill    = color.NRGBA{50, 51, 57, 255}
	plateHi    = color.NRGBA{212, 214, 220, 255}
	plateRim   = color.NRGBA{178, 181, 189, 255}
	plate      = color.NRGBA{139, 142, 150, 255}
	plateLip   = color.NRGBA{82, 87, 97, 255}
	sunkHi     = color.NRGBA{140, 144, 152, 255}
	sunk       = color.NRGBA{92, 97, 108, 255}
	sunkLo     = color.NRGBA{67, 72, 80, 255}
	knobHi     = color.NRGBA{224, 226, 230, 255}
	knob       = color.NRGBA{168, 170, 176, 255}
	knobLo     = color.NRGBA{88, 93, 105, 255}
	accentHi   = color.NRGBA{253, 215, 100, 255}
	accent     = color.NRGBA{246, 184, 52, 255}
	accentLo   = color.NRGBA{190, 128, 30, 255}
	hazardDark = color.NRGBA{22, 22, 24, 255}
	red        = color.NRGBA{120, 52, 54, 255}
	redHi      = color.NRGBA{170, 90, 90, 255}
	redLo      = color.NRGBA{80, 34, 36, 255}
)

type canvas struct{ *image.NRGBA }

func newCanvas(w, h int) canvas { return canvas{image.NewNRGBA(image.Rect(0, 0, w, h))} }

func (c canvas) w() int { return c.Bounds().Dx() }
func (c canvas) h() int { return c.Bounds().Dy() }

func (c canvas) rect(x0, y0, x1, y1 int, col color.NRGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.SetNRGBA(x, y, col)
		}
	}
}

// mask is the set of pixels a shape covers.
type mask func(x, y int) bool

// rounded is a w×h rectangle at x0, y0 with its corners cut by r pixels in
// the pixel art way: r 1 drops the corner pixel, r 2 the corner and its two
// neighbours.
func rounded(x0, y0, w, h, r int) mask {
	return func(x, y int) bool {
		x, y = x-x0, y-y0
		if x < 0 || y < 0 || x >= w || y >= h {
			return false
		}
		dx := min(x, w-1-x)
		dy := min(y, h-1-y)
		return dx+dy >= r
	}
}

// disc is a circle of diameter d at x0, y0.
func disc(x0, y0, d int) mask {
	r := float64(d) / 2
	return func(x, y int) bool {
		fx, fy := float64(x-x0)+0.5-r, float64(y-y0)+0.5-r
		return fx*fx+fy*fy <= r*r+0.3
	}
}

// fill paints the pixels of m with col.
func (c canvas) fill(m mask, col color.NRGBA) {
	for y := range c.h() {
		for x := range c.w() {
			if m(x, y) {
				c.SetNRGBA(x, y, col)
			}
		}
	}
}

// edge reports whether (x, y) is in m and next to a pixel outside it.
func edge(m mask, x, y int) bool {
	if !m(x, y) {
		return false
	}
	return !m(x+1, y) || !m(x-1, y) || !m(x, y+1) || !m(x, y-1)
}

// shell paints the outer ring of m with col.
func (c canvas) shell(m mask, col color.NRGBA) {
	for y := range c.h() {
		for x := range c.w() {
			if edge(m, x, y) {
				c.SetNRGBA(x, y, col)
			}
		}
	}
}

// inner is m without its outer ring.
func inner(m mask) mask {
	return func(x, y int) bool { return m(x, y) && !edge(m, x, y) }
}

// lit paints the outer ring of m: its top and left in hi, its bottom and
// right in lo.
func (c canvas) lit(m mask, hi, lo color.NRGBA) {
	for y := range c.h() {
		for x := range c.w() {
			if !edge(m, x, y) {
				continue
			}
			if !m(x, y+1) || !m(x+1, y) {
				c.SetNRGBA(x, y, lo)
			} else {
				c.SetNRGBA(x, y, hi)
			}
		}
	}
}

// button is a raised plate w×h: an outline, a bright rim on top, a lighter
// left side, a face, a light line along its bottom and a dark lip under it.
// sunken draws it pressed: one pixel lower, darker and without the lip.
func button(w, h int, face, rim, hi, lip color.NRGBA, sunken bool) canvas {
	c := newCanvas(w, h)
	top := 0
	if sunken {
		top = 2
	}
	body := rounded(0, top, w, h-top, 2)
	c.fill(body, outline)
	in := inner(body)
	c.fill(in, face)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, hi)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x-1, y) && in(x, y-1) }, rim)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x+1, y) && in(x, y-1) }, rim)
	if !sunken {
		lipTop := h - 4
		c.fill(func(x, y int) bool { return in(x, y) && y >= lipTop }, lip)
		c.fill(func(x, y int) bool { return in(x, y) && y == lipTop-1 }, rim)
	}
	return c
}

// slot is a sunken plate, the square of an item.
func slot(face, hi, lo color.NRGBA) canvas {
	c := newCanvas(18, 18)
	m := rounded(0, 0, 18, 18, 1)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, face)
	c.lit(in, lo, hi)
	return c
}

// bar is a dark rounded strip sunk into the window, the panels and fields.
func bar(w, h int) canvas {
	c := newCanvas(w, h)
	m := rounded(0, 0, w, h, 2)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, barFill)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, recess)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y+1) }, steel)
	return c
}

// window is the window: a steel frame with a riveted plate in each corner, a
// recessed band along the top and the bottom with yellow and black hazard
// stripes by the corners, and the charcoal inside. It is nine-sliced by
// windowCorner × windowEdge so the corners keep their size.
const windowW, windowH, windowCorner, windowEdge, windowSide = 80, 32, 34, 8, 5

func window() canvas {
	c := newCanvas(windowW, windowH)
	frame := rounded(0, 0, windowW, windowH, 2)
	c.fill(frame, outline)
	c.fill(inner(frame), steel)
	c.lit(inner(frame), steelHi, steelLo)
	c.rect(windowSide, windowEdge, windowW-windowSide, windowH-windowEdge, windowFill)
	c.rect(windowSide-1, windowEdge, windowSide, windowH-windowEdge, outline)
	c.rect(windowW-windowSide, windowEdge, windowW-windowSide+1, windowH-windowEdge, outline)
	for _, top := range []bool{true, false} {
		y0 := 2
		if !top {
			y0 = windowH - windowEdge + 1
		}
		band := windowEdge - 3
		c.rect(windowSide+4, y0, windowW-windowSide-4, y0+band, recess)
		c.rect(windowSide+4, y0+band-1, windowW-windowSide-4, y0+band, steelLo)
		for _, left := range []bool{true, false} {
			stripes(c, y0, band, left)
			rivet(c, left, top)
		}
		inLine := windowEdge - 1
		if !top {
			inLine = windowH - windowEdge
		}
		c.rect(windowSide, inLine, windowW-windowSide, inLine+1, outline)
	}
	return c
}

// stripes paints the hazard stripes of a band: slanted yellow bars two
// pixels wide with two dark between, from the corner plate to the end of the
// corner slice.
func stripes(c canvas, y0, band int, left bool) {
	x0, x1 := windowSide+4, windowCorner-1
	for y := y0; y < y0+band-1; y++ {
		for x := x0; x < x1; x++ {
			px := x
			if !left {
				px = windowW - 1 - x
			}
			col := hazardDark
			if (x+y0+band-y)%4 < 2 {
				col = accent
				if y == y0 {
					col = accentHi
				}
			}
			c.SetNRGBA(px, y, col)
		}
	}
}

// rivet paints the corner plate: a lighter square over the frame with a
// round bolt in it.
func rivet(c canvas, left, top bool) {
	at := func(x, y int, col color.NRGBA) {
		if !left {
			x = windowW - 1 - x
		}
		if !top {
			y = windowH - 1 - y
		}
		c.SetNRGBA(x, y, col)
	}
	for y := 1; y < windowEdge; y++ {
		for x := 1; x < windowSide+4; x++ {
			if x+y > windowSide+windowEdge+1 {
				continue
			}
			col := steel
			switch {
			case y == 1 || x == 1:
				col = steelHi
			case x+y == windowSide+windowEdge+1:
				col = outline
			}
			at(x, y, col)
		}
	}
	at(3, 3, steelHi)
	at(4, 3, steelLo)
	at(3, 4, steelLo)
	at(4, 4, outline)
}

// toggle is a switch, 30×16: a rounded track (yellow when on) and a round
// knob at its end.
func toggle(on, hover bool) canvas {
	c := newCanvas(30, 16)
	track := rounded(2, 3, 26, 10, 2)
	c.fill(track, outline)
	fill, hi := recess, steelLo
	if on {
		fill, hi = accent, accentHi
	}
	in := inner(track)
	c.fill(in, fill)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, hi)
	kx := 0
	if on {
		kx = 14
	}
	k := disc(kx, 0, 16)
	c.fill(k, outline)
	face := knob
	if hover {
		face = knobHi
	}
	ki := inner(k)
	c.fill(ki, face)
	c.lit(ki, knobHi, knobLo)
	c.fill(inner(inner(ki)), face)
	return c
}

// closeButton is a small raised button with a dark X.
func closeButton(face, rim, hi, lip color.NRGBA, sunken bool) canvas {
	c := button(15, 15, face, rim, hi, lip, sunken)
	dy := 0
	if sunken {
		dy = 1
	}
	for i := range 5 {
		for _, p := range [][2]int{{5 + i, 4 + i}, {9 - i, 4 + i}} {
			c.SetNRGBA(p[0], p[1]+dy, outline)
			c.SetNRGBA(p[0]+1, p[1]+dy, outline)
		}
	}
	return c
}

// brackets are the four yellow corner marks of the slot under the mouse,
// nine-sliced by 5 so they stay in the corners.
func brackets() canvas {
	c := newCanvas(16, 16)
	mark := func(x, y int) bool {
		x, y = min(x, 15-x), min(y, 15-y)
		return (x < 2 && y < 5) || (y < 2 && x < 5)
	}
	c.fill(func(x, y int) bool { return mark(x, y) }, accent)
	c.fill(func(x, y int) bool {
		if !mark(x, y) {
			return false
		}
		x, y = min(x, 15-x), min(y, 15-y)
		return x == 0 || y == 0
	}, accentHi)
	return c
}

// pill is a vertical rounded bar w×h with lit edges: the scroll thumb and its
// track.
func pill(w, h int, face, hi, lo color.NRGBA) canvas {
	c := newCanvas(w, h)
	m := rounded(0, 0, w, h, 1)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, face)
	c.lit(in, hi, lo)
	return c
}

// tab draws a top tab: a rounded top, open at the bottom where it meets the
// window; front tabs carry the window's fill and a yellow line on top.
func tab(fill, top color.NRGBA, front bool) canvas {
	c := newCanvas(12, 11)
	m := rounded(0, 0, 12, 13, 2)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, fill)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, top)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x-1, y) && in(x, y-1) }, steelHi)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x+1, y) && in(x, y-1) }, steelLo)
	if !front {
		c.rect(0, 10, 12, 11, outline)
	}
	return c
}

// arrow draws the crafting and smelting arrow, a shaft and a head with a dark
// outline and a light top edge, w×h.
func arrow(w, h int, col, hi color.NRGBA) canvas {
	c := newCanvas(w, h)
	mid := h / 2
	head := mid
	shape := func(x, y int) bool {
		if x < 1 || x >= w-1 {
			return false
		}
		if x < w-1-head {
			return y >= mid-2 && y <= mid+2
		}
		d := x - (w - 1 - head)
		return y >= 1+d && y <= h-2-d
	}
	grown := func(x, y int) bool {
		return shape(x, y) || shape(x+1, y) || shape(x-1, y) || shape(x, y+1) || shape(x, y-1)
	}
	c.fill(grown, outline)
	c.fill(shape, col)
	c.fill(func(x, y int) bool { return shape(x, y) && !shape(x, y-1) }, hi)
	return c
}

var flameRows = []string{
	"......#......",
	".....##......",
	"..#..###..#..",
	"..##.###..##.",
	".###.####.##.",
	".####*###.###",
	".##*##**#####",
	"####**##*####",
	"###*****##*##",
	"####*****####",
	".###*****###.",
	"..#########..",
	"...#######...",
}

var armorIcons = map[string][]string{
	"helmet": {
		"................",
		"................",
		"................",
		"....########....",
		"...##########...",
		"..############..",
		"..############..",
		"..###......###..",
		"..###......###..",
		"..###......###..",
		"..##........##..",
	},
	"chestplate": {
		"................",
		"..####....####..",
		".######..######.",
		".##############.",
		".##############.",
		"..############..",
		"....########....",
		"....########....",
		"....########....",
		"....########....",
		"....########....",
		"....########....",
		"....########....",
	},
	"leggings": {
		"................",
		"...##########...",
		"...##########...",
		"...##########...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
		"...####..####...",
	},
	"boots": {
		"................",
		"................",
		"................",
		"................",
		"................",
		"...###....###...",
		"...###....###...",
		"...###....###...",
		"...###....###...",
		"..####....####..",
		".#####....#####.",
		".#####....#####.",
	},
	"shield": {
		"................",
		"...##########...",
		"...##########...",
		"...##########...",
		"...##########...",
		"...##########...",
		"...##########...",
		"....########....",
		"....########....",
		".....######.....",
		"......####......",
	},
}

// rows draws rows of '#' (body) and '*' (core) on a w×h picture, y0 down.
func rows(w, h, y0 int, lines []string, body, core color.NRGBA) canvas {
	c := newCanvas(w, h)
	for y, line := range lines {
		for x, ch := range line {
			switch ch {
			case '#':
				c.SetNRGBA(x, y0+y, body)
			case '*':
				c.SetNRGBA(x, y0+y, core)
			}
		}
	}
	return c
}

// mix moves every drawn pixel of c toward col by t.
func mix(c canvas, col color.NRGBA, t float64) canvas {
	out := newCanvas(c.w(), c.h())
	for y := range c.h() {
		for x := range c.w() {
			p := c.NRGBAAt(x, y)
			if p.A == 0 {
				continue
			}
			m := func(a, b uint8) uint8 { return uint8(math.Round(float64(a)*(1-t) + float64(b)*t)) }
			out.SetNRGBA(x, y, color.NRGBA{m(p.R, col.R), m(p.G, col.G), m(p.B, col.B), p.A})
		}
	}
	return out
}

// save writes the picture name; n is its nine-slice edges ("" for a picture
// drawn whole).
func save(name string, img image.Image, n string) {
	path := filepath.Join(dir, name)
	imgio.Save(path+".png", img)
	if n == "" {
		_ = os.Remove(path + ".json")
		return
	}
	b := img.Bounds()
	desc := fmt.Sprintf("{ \"base_size\": [ %d, %d ], \"nineslice_size\": %s }\n", b.Dx(), b.Dy(), n)
	if err := os.WriteFile(path+".json", []byte(desc), 0o644); err != nil {
		panic(err)
	}
}

func solid(col color.NRGBA) canvas {
	c := newCanvas(1, 1)
	c.SetNRGBA(0, 0, col)
	return c
}

func main() {
	if err := os.MkdirAll(filepath.Join(dir, "sg"), 0o755); err != nil {
		panic(err)
	}
	n := fmt.Sprintf("[ %d, %d, %d, %d ]", windowCorner, windowEdge, windowCorner, windowEdge)
	save("dialog_background_opaque", window(), n)
	save("dialog_background_opaque_overlap_bottom", window(), n)

	save("button_borderless_light", button(16, 18, plate, plateRim, plateHi, plateLip, false), "[ 4, 4, 4, 6 ]")
	save("button_borderless_lighthover", button(16, 18, accent, accentHi, accentHi, accentLo, false), "[ 4, 4, 4, 6 ]")
	save("button_borderless_lightpressed", button(16, 18, sunk, sunkLo, sunkHi, sunkLo, true), "[ 4, 4, 4, 6 ]")
	save("sg/button", button(16, 18, steelFace, steelRim, steelHi, steelLo, false), "[ 4, 4, 4, 6 ]")
	save("sg/button_hover", button(16, 18, steelLit, accent, accentHi, steelLo, false), "[ 4, 4, 4, 6 ]")
	save("sg/button_pressed", button(16, 18, steelLo, steel, steelRim, steelLo, true), "[ 4, 4, 4, 6 ]")
	save("close_button_default_light", closeButton(plate, plateRim, plateHi, plateLip, false), "")
	save("close_button_hover_light", closeButton(accent, accentHi, accentHi, accentLo, false), "")
	save("close_button_pressed_light", closeButton(sunk, sunkLo, sunkHi, sunkLo, true), "")

	cell := slot(sunk, sunkHi, sunkLo)
	for _, name := range []string{"cell_image", "cell_image_normal", "recipe_book_item_bg", "recipe_book_dark_button"} {
		save(name, cell, "2")
	}
	save("cell_image_invert", slot(plate, plateHi, plateLip), "2")
	save("recipe_book_light_button", slot(plate, plateHi, plateLip), "2")
	save("cell_image_darkgrey", slot(sunkLo, sunk, recess), "2")
	save("recipe_book_dark_button_pressed", slot(sunkLo, sunk, recess), "2")
	save("cell_image_red", slot(red, redHi, redLo), "2")
	save("recipe_book_red_button", slot(red, redHi, redLo), "2")
	save("highlight_slot", brackets(), "5")
	save("focus_border_white", pill(5, 5, clear, accentHi, accentHi), "1")

	panel := bar(12, 12)
	for _, name := range []string{"sg/panel", "recipe_back_panel", "player_preview_border", "toolbar_background", "edit_box_indent"} {
		save(name, panel, "3")
	}
	save("edit_box_indent_hover", mix(panel, accent, 0.25), "3")
	save("recipe_book_pane_bg", solid(barFill), "")

	save("toggle_on", toggle(true, false), "")
	save("toggle_on_hover", toggle(true, true), "")
	save("toggle_off", toggle(false, false), "")
	save("toggle_off_hover", toggle(false, true), "")

	thumb := pill(5, 10, accent, accentHi, accentLo)
	save("ScrollHandle", thumb, "[ 2, 3, 2, 3 ]")
	save("ScrollBox", thumb, "[ 2, 3, 2, 3 ]")
	save("ScrollGutterWithBG", pill(5, 10, recess, outline, steel), "[ 2, 3, 2, 3 ]")
	save("ScrollRail", solid(recess), "")

	for _, t := range []struct {
		kind, state string
		fill, top   color.NRGBA
	}{
		{"Back", "", steelLo, steel},
		{"Back", "Hover", steel, accent},
		{"Front", "", windowFill, accent},
		{"Front", "Hover", windowFill, accentHi},
	} {
		img := tab(t.fill, t.top, t.kind == "Front")
		for _, side := range []string{"", "LeftMost", "RightMost"} {
			save("TabTop"+t.kind+side+t.state, img, "4")
		}
	}

	save("arrow", arrow(16, 13, steel, steelHi), "")
	save("arrow_large", arrow(22, 15, steel, steelHi), "")
	save("arrow_inactive", arrow(22, 15, steel, steelHi), "")
	save("arrow_active", arrow(22, 15, accent, accentHi), "")
	save("flame_empty_image", rows(13, 13, 0, flameRows, steel, steelLo), "")
	save("flame_full_image", rows(13, 13, 0, flameRows, accent, accentHi), "")
	for name, lines := range armorIcons {
		save("empty_armor_slot_"+name, rows(16, 16, 2, lines, steel, steel), "")
	}
}
