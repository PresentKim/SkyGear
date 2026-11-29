// Command themetex draws the theme's UI pictures as pixel art, one pixel a UI
// unit (docs/tech/ui-style.md): a charcoal window in a steel frame with
// riveted corners, a hazard stripe strip, dark steel and light grey raised
// buttons with a lip, sunken slots, round-knobbed switches and yellow marks.
// The shapes are drawn from rules (rounded corners, circles, mirrored corners)
// so every edge stays even. Pictures only container screens use go to the
// game's own paths (textures/ui/<vanilla name>.png) with the game's nine-slice
// insets; the rest go to textures/ui/sg, which our screens and the container
// screens' variables point at (docs/plans/2026-11-29-ui-theme-scope.md). Run
// it from the repository root: go run ./tools/themetex
package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

const dir = "assets/resourcepack/sgui/textures/ui"

var (
	clear      = color.NRGBA{}
	outline    = color.NRGBA{10, 11, 14, 255}
	well       = color.NRGBA{28, 30, 36, 255}
	wellShade  = color.NRGBA{20, 22, 27, 255}
	slotFace   = color.NRGBA{38, 41, 48, 255}
	windowFill = color.NRGBA{47, 50, 58, 255}
	frameLo    = color.NRGBA{52, 56, 64, 255}
	muted      = color.NRGBA{66, 71, 82, 255}
	steel      = color.NRGBA{92, 97, 108, 255}
	frameHi    = color.NRGBA{150, 155, 165, 255}
	btnFace    = color.NRGBA{74, 79, 90, 255}
	btnRim     = color.NRGBA{98, 103, 114, 255}
	btnHi      = color.NRGBA{128, 133, 144, 255}
	btnLip     = color.NRGBA{36, 40, 48, 255}
	plateFace  = color.NRGBA{168, 171, 178, 255}
	plateRim   = color.NRGBA{190, 193, 200, 255}
	plateHi    = color.NRGBA{214, 216, 222, 255}
	plateLip   = color.NRGBA{82, 87, 97, 255}
	plateDown  = color.NRGBA{139, 142, 150, 255}
	accentHi   = color.NRGBA{253, 215, 100, 255}
	accent     = color.NRGBA{246, 184, 52, 255}
	accentLo   = color.NRGBA{190, 128, 30, 255}
	hazardDark = color.NRGBA{22, 22, 24, 255}
	invalid    = color.NRGBA{170, 60, 60, 255}
	wash       = color.NRGBA{255, 255, 255, 40}
	white      = color.NRGBA{255, 255, 255, 255}
	tipFill    = color.NRGBA{28, 30, 36, 240}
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
		return min(x, w-1-x)+min(y, h-1-y) >= r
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
	return m(x, y) && (!m(x+1, y) || !m(x-1, y) || !m(x, y+1) || !m(x, y-1))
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

// window is the window, 16×16 nine-sliced by 4 like the game's: a black
// edge, a lit steel ring, an inner black line and the charcoal inside, so
// content laid out for the game's window keeps its place. Each corner holds
// a rivet.
func window() canvas {
	c := newCanvas(16, 16)
	m := rounded(0, 0, 16, 16, 1)
	c.fill(m, outline)
	ring := inner(m)
	c.fill(ring, steel)
	c.lit(ring, frameHi, frameLo)
	c.fill(inner(inner(ring)), outline)
	c.rect(4, 4, 12, 12, windowFill)
	for _, x := range []int{1, 13} {
		for _, y := range []int{1, 13} {
			c.SetNRGBA(x, y, frameHi)
			c.SetNRGBA(x+1, y, steel)
			c.SetNRGBA(x, y+1, steel)
			c.SetNRGBA(x+1, y+1, outline)
		}
	}
	return c
}

// hazard is a strip of yellow and black hazard stripes, 24×5, slanted at 45
// degrees with a black edge above and below; our windows lay it on their top
// corners.
func hazard() canvas {
	c := newCanvas(24, 5)
	c.rect(0, 0, 24, 5, outline)
	for y := 1; y < 4; y++ {
		for x := 1; x < 23; x++ {
			col := hazardDark
			if (x+y)%4 < 2 {
				col = accent
			}
			c.SetNRGBA(x, y, col)
		}
	}
	return c
}

// button is a raised plate w×h: an outline, a bright line on top, lit sides,
// a face, a light line along its bottom and a dark lip under it. sunken
// draws it pressed: two pixels lower and without the lip.
func button(w, h int, edgeCol, face, rim, hi, lip color.NRGBA, sunken bool) canvas {
	c := newCanvas(w, h)
	top := 0
	if sunken {
		top = 2
	}
	body := rounded(0, top, w, h-top, 2)
	c.fill(body, edgeCol)
	in := inner(body)
	c.fill(in, face)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, hi)
	c.fill(func(x, y int) bool { return in(x, y) && (!in(x-1, y) || !in(x+1, y)) && in(x, y-1) }, rim)
	if !sunken {
		c.fill(func(x, y int) bool { return in(x, y) && y >= h-4 }, lip)
		c.fill(func(x, y int) bool { return in(x, y) && y == h-5 }, rim)
	}
	return c
}

func plate(state string) canvas {
	switch state {
	case "hover":
		return button(16, 18, accent, plateFace, plateRim, accentHi, plateLip, false)
	case "pressed":
		return button(16, 18, outline, plateDown, plateFace, plateRim, plateLip, true)
	}
	return button(16, 18, outline, plateFace, plateRim, plateHi, plateLip, false)
}

func steelButton(state string) canvas {
	switch state {
	case "hover":
		return button(16, 18, accent, btnFace, btnRim, accentHi, btnLip, false)
	case "pressed":
		return button(16, 18, outline, btnLip, btnFace, btnRim, btnLip, true)
	}
	return button(16, 18, outline, btnFace, btnRim, btnHi, btnLip, false)
}

// closeButton is a small light plate with a dark X.
func closeButton(state string) canvas {
	edgeCol, face, rim, hi, sunken := outline, plateFace, plateRim, plateHi, false
	switch state {
	case "hover":
		edgeCol, hi = accent, accentHi
	case "pressed":
		face, rim, hi, sunken = plateDown, plateFace, plateRim, true
	}
	c := button(15, 15, edgeCol, face, rim, hi, plateLip, sunken)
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

// slot is the square of an item, sunk into the window: darker than the
// window, shaded on top and left, lit on the bottom and right. ring, if set,
// paints the ring inside the edge (a red ring marks a recipe that cannot be
// made).
func slot(face color.NRGBA, ring *color.NRGBA) canvas {
	c := newCanvas(18, 18)
	m := rounded(0, 0, 18, 18, 1)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, face)
	c.lit(in, well, steel)
	if ring != nil {
		c.fill(func(x, y int) bool { return edge(inner(in), x, y) }, *ring)
	}
	return c
}

// brackets lie over the slot under the pointer: a faint light wash and four
// yellow corner marks, nine-sliced by 5 so the marks stay in the corners.
func brackets() canvas {
	c := newCanvas(16, 16)
	c.rect(0, 0, 16, 16, wash)
	for y := range 16 {
		for x := range 16 {
			dx, dy := min(x, 15-x), min(y, 15-y)
			switch {
			case dx == 0 && dy == 0:
				c.SetNRGBA(x, y, accentHi)
			case (dx == 0 && dy < 4) || (dy == 0 && dx < 4):
				c.SetNRGBA(x, y, accent)
			}
		}
	}
	return c
}

// well is a dark strip sunk into the window: panels, fields, the control bar.
func wellBox(edgeCol color.NRGBA) canvas {
	c := newCanvas(12, 12)
	m := rounded(0, 0, 12, 12, 1)
	c.fill(m, edgeCol)
	in := inner(m)
	c.fill(in, well)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, wellShade)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y+1) }, steel)
	return c
}

// tooltip is the frame of a tooltip: a black edge, a steel ring, a yellow
// line on top and a dark, slightly clear inside.
func tooltip() canvas {
	c := newCanvas(8, 8)
	c.rect(0, 0, 8, 8, outline)
	c.rect(1, 1, 7, 7, steel)
	c.rect(2, 2, 6, 6, tipFill)
	c.rect(2, 2, 6, 3, accent)
	return c
}

// ring is a one pixel ring of col around a clear middle, w×h.
func ring(w, h int, col color.NRGBA) canvas {
	c := newCanvas(w, h)
	c.fill(func(x, y int) bool { return edge(rounded(0, 0, w, h, 0), x, y) }, col)
	return c
}

// thumb is the scroll thumb: a yellow bar lit on the left and shaded on the
// right.
func thumb(w, h int) canvas {
	c := newCanvas(w, h)
	m := rounded(0, 0, w, h, 1)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, accent)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x-1, y) }, accentHi)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x+1, y) }, accentLo)
	return c
}

// track is the groove a scroll thumb runs in.
func track(w, h int) canvas {
	c := newCanvas(w, h)
	m := rounded(0, 0, w, h, 1)
	c.fill(m, outline)
	c.fill(inner(m), well)
	return c
}

// tab is a top tab, 12×11 nine-sliced by 4 like the game's. A back tab is
// closed at the bottom; a front tab's lower four rows are the window's
// colour across its whole width, so it opens into the window over the
// window's top edge.
func tab(fill, top color.NRGBA, front bool) canvas {
	c := newCanvas(12, 11)
	m := rounded(0, 0, 12, 13, 1)
	c.fill(m, outline)
	in := inner(m)
	c.fill(in, fill)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, top)
	if front {
		c.fill(func(x, y int) bool { return in(x, y) && y == 2 }, top)
		c.rect(0, 7, 12, 11, windowFill)
		return c
	}
	c.rect(0, 10, 12, 11, outline)
	return c
}

// toggle is a switch, 30×16: a rounded track (yellow when on) and a round
// knob at its end.
func toggle(on, hover bool) canvas {
	c := newCanvas(30, 16)
	tr := rounded(2, 3, 26, 10, 2)
	c.fill(tr, outline)
	fill, hi := well, wellShade
	if on {
		fill, hi = accent, accentHi
	}
	in := inner(tr)
	c.fill(in, fill)
	c.fill(func(x, y int) bool { return in(x, y) && !in(x, y-1) }, hi)
	kx := 0
	if on {
		kx = 14
	}
	k := disc(kx, 0, 16)
	c.fill(k, outline)
	face := plateFace
	if hover {
		face = plateHi
	}
	ki := inner(k)
	c.fill(ki, face)
	c.lit(ki, plateHi, plateLip)
	c.fill(inner(inner(ki)), face)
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
	c.fill(func(x, y int) bool {
		return shape(x, y) || shape(x+1, y) || shape(x-1, y) || shape(x, y+1) || shape(x, y-1)
	}, outline)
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

func solid(col color.NRGBA) canvas {
	c := newCanvas(1, 1)
	c.SetNRGBA(0, 0, col)
	return c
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

func main() {
	if err := os.MkdirAll(filepath.Join(dir, "sg"), 0o755); err != nil {
		panic(err)
	}

	save("sg/window", window(), "4")
	save("dialog_background_opaque_overlap_bottom", window(), "4")
	save("sg/hazard", hazard(), "")
	save("sg/panel", wellBox(outline), "3")
	save("sg/field", wellBox(outline), "3")
	save("sg/field_hover", wellBox(accent), "3")
	save("toolbar_background", wellBox(outline), "3")
	save("player_preview_border", wellBox(outline), "3")
	save("sg/tooltip", tooltip(), "3")
	save("sg/focus", ring(5, 5, white), "1")

	for _, state := range []string{"", "hover", "pressed"} {
		suffix := ""
		if state != "" {
			suffix = "_" + state
		}
		save("sg/button"+suffix, steelButton(state), "[ 4, 4, 4, 6 ]")
		save("sg/plate"+suffix, plate(state), "[ 4, 4, 4, 6 ]")
		save("sg/close"+suffix, closeButton(state), "")
		vanilla := map[string]string{"": "default", "hover": "hover", "pressed": "pressed"}[state]
		save("close_button_"+vanilla+"_light", closeButton(state), "")
	}

	red := invalid
	for _, name := range []string{"cell_image", "cell_image_normal", "recipe_book_item_bg", "recipe_book_dark_button"} {
		save(name, slot(slotFace, nil), "2")
	}
	save("cell_image_invert", slot(muted, nil), "2")
	save("recipe_book_light_button", slot(muted, nil), "2")
	save("cell_image_darkgrey", slot(well, nil), "2")
	save("recipe_book_dark_button_pressed", slot(well, nil), "2")
	save("cell_image_red", slot(slotFace, &red), "2")
	save("recipe_book_red_button", slot(slotFace, &red), "2")
	save("highlight_slot", brackets(), "5")
	save("recipe_book_pane_bg", solid(well), "")

	scroll := thumb(6, 12)
	save("sg/scroll_thumb", scroll, "[ 2, 3, 2, 3 ]")
	save("ScrollBox", scroll, "[ 2, 3, 2, 3 ]")
	save("sg/scroll_track", track(6, 8), "2")
	save("ScrollGutterWithBG", track(6, 8), "2")

	for _, t := range []struct {
		kind, state string
		fill, top   color.NRGBA
	}{
		{"Back", "", frameLo, steel},
		{"Back", "Hover", frameLo, accent},
		{"Front", "", windowFill, accent},
		{"Front", "Hover", windowFill, accentHi},
	} {
		img := tab(t.fill, t.top, t.kind == "Front")
		for _, side := range []string{"", "LeftMost", "RightMost"} {
			save("TabTop"+t.kind+side+t.state, img, "4")
		}
		name := "sg/tab_" + map[string]string{"Back": "back", "Front": "front"}[t.kind]
		if t.state != "" {
			name += "_hover"
		}
		save(name, img, "4")
	}

	save("sg/toggle_on", toggle(true, false), "")
	save("sg/toggle_on_hover", toggle(true, true), "")
	save("sg/toggle_off", toggle(false, false), "")
	save("sg/toggle_off_hover", toggle(false, true), "")

	save("arrow_large", arrow(22, 15, steel, frameHi), "")
	save("arrow_inactive", arrow(22, 15, steel, frameHi), "")
	save("arrow_active", arrow(22, 15, accent, accentHi), "")
	save("flame_empty_image", rows(13, 13, 0, flameRows, steel, frameLo), "")
	save("flame_full_image", rows(13, 13, 0, flameRows, accent, accentHi), "")
	for name, lines := range armorIcons {
		save("empty_armor_slot_"+name, rows(16, 16, 2, lines, muted, muted), "")
	}
}
