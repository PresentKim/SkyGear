// Command themetex draws the theme's UI pictures as pixel art, one pixel a UI
// unit, in the Ore UI style of the "Minecraft - Ore UI Style" Figma community
// file (docs/tech/ui-style.md): square corners, a one pixel #1E1E1F outline,
// bevelled buttons with a light top and left line, a lighter right and bottom
// edge and a two pixel shadow under the face, dark popup bodies, sunken text
// boxes and the white selection colour. One Figma pixel is a quarter of a UI
// pixel. Pictures only container screens use go to the game's own paths
// (textures/ui/<vanilla name>.png) with the game's nine-slice insets; the rest
// go to textures/ui/sg, which our screens and the container screens' variables
// point at (docs/plans/2026-11-29-ui-theme-scope.md). Run it from the
// repository root: go run ./tools/themetex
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

func hex(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func alpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

// over is c laid over base at opacity a, the way Figma composes a translucent
// stroke on a face.
func over(base, c color.NRGBA, a float64) color.NRGBA {
	mix := func(b, t uint8) uint8 { return uint8(float64(b)*(1-a) + float64(t)*a + 0.5) }
	return color.NRGBA{mix(base.R, c.R), mix(base.G, c.G), mix(base.B, c.B), 255}
}

var (
	clear       = color.NRGBA{}
	outline     = hex(0x1E1E1F)
	white       = hex(0xFFFFFF)
	black       = hex(0x000000)
	popupBody   = hex(0x373A39)
	popupHead   = hex(0x585959)
	popupEdge   = hex(0x636562)
	navBody     = hex(0x313233)
	inset       = hex(0x242425)
	card        = hex(0x48494A)
	cardOutline = hex(0x6D6D6E)
	slotFace    = hex(0x2B2C2C)
	dividerLo   = hex(0x454647)
	offFace     = hex(0x8C8D90)
	offEdge     = hex(0xA3A4A6)
	invalidRing = hex(0xC93636)
	muted       = hex(0x5A5B5C)
	pastelOr    = hex(0xFFB98A)
	pastelYel   = hex(0xFFEC72)
	arrowOn     = hex(0xE6E8EB)
)

// kind is a colour kind of the Ore UI button: its face, edge and shadow at
// rest, under the pointer and pressed, and how strong the white top and left
// line is (20% at rest, 40% on the coloured kinds when hovered or pressed).
type kind struct {
	face, faceHover, facePressed color.NRGBA
	edge, edgeHover              color.NRGBA
	shadow                       color.NRGBA
	hiRest, hiActive             float64
}

var (
	general = kind{
		face: hex(0xD0D1D5), faceHover: hex(0xB1B2B6), facePressed: hex(0xB1B2B6),
		edge: hex(0xE3E3E5), edgeHover: hex(0xE3E3E5), shadow: hex(0x59595B),
		hiRest: 0.2, hiActive: 0.2,
	}
	generalDark = kind{
		face: hex(0x515453), faceHover: hex(0x585959), facePressed: hex(0x373A39),
		edge: hex(0x636562), edgeHover: hex(0x636562), shadow: hex(0x373A39),
		hiRest: 0.2, hiActive: 0.2,
	}
	colored = kind{
		face: hex(0x387E24), faceHover: hex(0x275B1A), facePressed: hex(0x1C4A12),
		edge: hex(0x50913D), edgeHover: hex(0x6B935F), shadow: hex(0x1D4D13),
		hiRest: 0.2, hiActive: 0.4,
	}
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

func (c canvas) blit(src canvas, x0, y0 int) {
	for y := range src.h() {
		for x := range src.w() {
			if p := src.NRGBAAt(x, y); p.A > 0 {
				c.SetNRGBA(x0+x, y0+y, p)
			}
		}
	}
}

// face fills x0..x1, y0..y1 (exclusive) with col, its right column and bottom
// row in edge and its top row and left column in hi, the Ore UI bevel of a
// Background frame with a Content frame on it.
func (c canvas) face(x0, y0, x1, y1 int, col, edge, hi color.NRGBA) {
	c.rect(x0, y0, x1, y1, col)
	c.rect(x0, y0, x1-1, y0+1, hi)
	c.rect(x0, y0, x0+1, y1-1, hi)
	c.rect(x1-1, y0, x1, y1, edge)
	c.rect(x0, y1-1, x1, y1, edge)
}

// bevel is an Ore UI button w×h: a one pixel outline around a face, the face
// two pixels above the outline's bottom row with its shadow in between.
// Pressed, the face drops three pixels and loses its shadow.
func bevel(w, h int, k kind, state string) canvas {
	c := newCanvas(w, h)
	switch state {
	case "pressed":
		c.rect(0, 3, w, h, outline)
		c.face(1, 4, w-1, h-1, k.facePressed, k.edgeHover, over(k.facePressed, white, k.hiActive))
	case "hover":
		c.rect(0, 0, w, h, outline)
		c.face(1, 1, w-1, h-3, k.faceHover, k.edgeHover, over(k.faceHover, white, k.hiActive))
		c.rect(1, h-3, w-1, h-1, k.shadow)
	default:
		c.rect(0, 0, w, h, outline)
		c.face(1, 1, w-1, h-3, k.face, k.edge, over(k.face, white, k.hiRest))
		c.rect(1, h-3, w-1, h-1, k.shadow)
	}
	return c
}

// window is the Popup body, 16×16 nine-sliced by 4 like the game's window: a
// one pixel outline around the body colour.
func window() canvas {
	c := newCanvas(16, 16)
	c.rect(0, 0, 16, 16, outline)
	c.rect(1, 1, 15, 15, popupBody)
	return c
}

// headedWindow is the Popup with its header band, 16×24 nine-sliced 16 at the
// top: the band is fifteen pixels of the header colour with the white top and
// left line and the edge colour on its right and bottom, and the body below.
// Our windows write their title in the band.
func headedWindow() canvas {
	c := newCanvas(16, 24)
	c.rect(0, 0, 16, 24, outline)
	c.rect(1, 1, 15, 23, popupBody)
	c.face(1, 1, 15, 16, popupHead, popupEdge, over(popupHead, white, 0.2))
	return c
}

// well is a box sunk into the window: an outline around the navigation bar
// colour, with the text box's two pixel inset along the top when sunk.
func well(edgeCol color.NRGBA, sunk bool) canvas {
	c := newCanvas(12, 12)
	c.rect(0, 0, 12, 12, edgeCol)
	c.rect(1, 1, 11, 11, navBody)
	if sunk {
		c.rect(1, 1, 11, 3, inset)
	}
	return c
}

// tooltip is the Toast: the background colour with a hard black shadow, half
// clear, two pixels right and down. The nine-slice of 3 keeps the shadow off
// the top right and bottom left corners.
func tooltip() canvas {
	c := newCanvas(8, 8)
	c.rect(2, 2, 8, 8, alpha(black, 128))
	c.rect(0, 0, 6, 6, alpha(outline, 245))
	return c
}

// ring is a one pixel ring of col around a clear middle, w×h.
func ring(w, h int, col color.NRGBA) canvas {
	c := newCanvas(w, h)
	c.rect(0, 0, w, h, col)
	c.rect(1, 1, w-1, h-1, clear)
	return c
}

// slot is the square of an item: an outline, an inset shade on top and left,
// a light divider line on the bottom and right and the face. ring, if set,
// paints the ring inside the edge (a red ring marks a recipe that cannot be
// made).
func slot(face color.NRGBA, ringCol *color.NRGBA) canvas {
	c := newCanvas(18, 18)
	c.rect(0, 0, 18, 18, outline)
	c.rect(1, 1, 17, 17, face)
	c.rect(1, 1, 17, 2, inset)
	c.rect(1, 1, 2, 17, inset)
	c.rect(2, 16, 17, 17, dividerLo)
	c.rect(16, 2, 17, 17, dividerLo)
	if ringCol != nil {
		c.blit(ring(14, 14, *ringCol), 2, 2)
	}
	return c
}

// focusSlot lies over the slot under the pointer: the white selection ring
// over a white wash at 10%, the dark theme's SeamlessButton hover.
func focusSlot() canvas {
	c := newCanvas(16, 16)
	c.rect(0, 0, 16, 16, alpha(white, 26))
	c.blit(ring(16, 16, white), 0, 0)
	return c
}

// thumb is the scroll thumb, a General button without its label, w×h.
func thumb(w, h int) canvas { return bevel(w, h, general, "") }

// track is the groove a scroll thumb runs in.
func track(w, h int) canvas {
	c := newCanvas(w, h)
	c.rect(0, 0, w, h, outline)
	c.rect(1, 1, w-1, h-1, navBody)
	return c
}

// tab is a top tab, 12×11 nine-sliced by 4 like the game's. A back tab is a
// General Dark face closed at the bottom; a front tab is the colour of the
// window part under it with the white selection line on top, and its lower
// four rows run the whole width so it opens into the window over the
// window's top edge.
func tab(face, edge color.NRGBA, front bool) canvas {
	c := newCanvas(12, 11)
	c.rect(0, 0, 12, 11, outline)
	if front {
		c.rect(1, 1, 11, 11, face)
		c.rect(1, 1, 11, 2, white)
		c.rect(0, 7, 12, 11, face)
		return c
	}
	c.face(1, 1, 11, 10, face, edge, over(face, white, 0.2))
	return c
}

// toggle is the Switch, 30×16: a track of the outline colour around a green
// face with a white "I" when on, a grey face with a dark "O" when off, and a
// General button as the handle over the other half.
func toggle(on, hover bool) canvas {
	c := newCanvas(30, 16)
	c.rect(0, 2, 30, 16, outline)
	state := ""
	if hover {
		state = "hover"
	}
	if on {
		c.face(1, 3, 29, 15, colored.face, colored.edge, colored.face)
		c.rect(7, 6, 8, 12, white)
		c.blit(bevel(15, 16, general, state), 15, 0)
		return c
	}
	c.face(1, 3, 29, 15, offFace, offEdge, offFace)
	c.blit(ring(5, 5, inset), 20, 7)
	c.blit(bevel(15, 16, general, state), 0, 0)
	return c
}

// arrow draws the crafting and smelting arrow, a shaft and a head with an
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
	for y := range h {
		for x := range w {
			switch {
			case shape(x, y) && !shape(x, y-1):
				c.SetNRGBA(x, y, hi)
			case shape(x, y):
				c.SetNRGBA(x, y, col)
			case shape(x+1, y) || shape(x-1, y) || shape(x, y+1) || shape(x, y-1):
				c.SetNRGBA(x, y, outline)
			}
		}
	}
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
	save("sg/window_head", headedWindow(), "[ 4, 16, 4, 4 ]")
	save("dialog_background_opaque_overlap_bottom", window(), "4")
	save("sg/panel", well(outline, false), "3")
	save("sg/field", well(outline, true), "3")
	save("sg/field_hover", well(white, true), "3")
	save("toolbar_background", well(outline, false), "3")
	save("player_preview_border", well(outline, false), "3")
	save("sg/tooltip", tooltip(), "3")
	save("sg/focus", ring(5, 5, white), "1")

	for _, state := range []string{"", "hover", "pressed"} {
		suffix := ""
		if state != "" {
			suffix = "_" + state
		}
		save("sg/button"+suffix, bevel(16, 18, generalDark, state), "[ 2, 5, 2, 4 ]")
		save("sg/plate"+suffix, bevel(16, 18, general, state), "[ 2, 5, 2, 4 ]")
	}

	red := invalidRing
	for _, name := range []string{"cell_image", "cell_image_normal", "recipe_book_item_bg", "recipe_book_dark_button"} {
		save(name, slot(slotFace, nil), "2")
	}
	save("cell_image_invert", slot(card, nil), "2")
	save("recipe_book_light_button", slot(card, nil), "2")
	save("cell_image_darkgrey", slot(inset, nil), "2")
	save("recipe_book_dark_button_pressed", slot(inset, nil), "2")
	save("cell_image_red", slot(slotFace, &red), "2")
	save("recipe_book_red_button", slot(slotFace, &red), "2")
	save("highlight_slot", focusSlot(), "1")
	save("recipe_book_pane_bg", solid(navBody), "")

	scroll := thumb(6, 12)
	save("sg/scroll_thumb", scroll, "[ 2, 2, 2, 4 ]")
	save("ScrollBox", scroll, "[ 2, 2, 2, 4 ]")
	save("sg/scroll_track", track(6, 8), "2")
	save("ScrollGutterWithBG", track(6, 8), "2")

	for _, t := range []struct {
		kind, state string
		img         canvas
		menu        canvas
	}{
		{"Back", "", tab(generalDark.face, generalDark.edge, false), tab(generalDark.face, generalDark.edge, false)},
		{"Back", "Hover", tab(generalDark.faceHover, generalDark.edgeHover, false), tab(generalDark.faceHover, generalDark.edgeHover, false)},
		{"Front", "", tab(popupBody, popupBody, true), tab(popupHead, popupHead, true)},
		{"Front", "Hover", tab(popupBody, popupBody, true), tab(popupHead, popupHead, true)},
	} {
		for _, side := range []string{"", "LeftMost", "RightMost"} {
			save("TabTop"+t.kind+side+t.state, t.img, "4")
		}
		name := "sg/tab_" + map[string]string{"Back": "back", "Front": "front"}[t.kind]
		if t.state != "" {
			name += "_hover"
		}
		save(name, t.menu, "4")
	}

	save("sg/toggle_on", toggle(true, false), "")
	save("sg/toggle_on_hover", toggle(true, true), "")
	save("sg/toggle_off", toggle(false, false), "")
	save("sg/toggle_off_hover", toggle(false, true), "")

	save("arrow_large", arrow(22, 15, cardOutline, offFace), "")
	save("arrow_inactive", arrow(22, 15, cardOutline, offFace), "")
	save("arrow_active", arrow(22, 15, arrowOn, white), "")
	save("flame_empty_image", rows(13, 13, 0, flameRows, card, card), "")
	save("flame_full_image", rows(13, 13, 0, flameRows, pastelOr, pastelYel), "")
	for name, lines := range armorIcons {
		save("empty_armor_slot_"+name, rows(16, 16, 2, lines, muted, muted), "")
	}
}
