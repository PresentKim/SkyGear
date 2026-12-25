// Command uitextures writes the textures of the menus
// (assets/resourcepack/sgui/textures/ui/sg: the chosen slot, the quest
// canvas, frames and the lobby's buttons) in the Ore UI colours, which the
// menu window and common/ui draw; the window, panel and buttons come from
// tools/themetex, the small icons (arrows, chevrons, the lobby's icons) from
// tools/icontex.
// Run it from the repository root: go run ./tools/uitextures writes the
// missing pictures, -f writes all.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/tools/internal/imgio"
)

const dir = "assets/resourcepack/sgui/textures/ui/sg"

var arrowColor = color.RGBA{245, 245, 245, 255}

// chosenBox is a slot drawn as the Ore UI selected card: the outline, a light
// ring, the selected fill and the white selection line along the bottom.
func chosenBox(size int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for x := range size {
		for y := range size {
			c := color.RGBA{0x6d, 0x6d, 0x6e, 255}
			switch {
			case x == 0 || y == 0 || x == size-1 || y == size-1:
				c = color.RGBA{0x1e, 0x1e, 0x1f, 255}
			case y == size-2:
				c = color.RGBA{255, 255, 255, 255}
			case x == 1 || y == 1 || x == size-2:
				c = color.RGBA{0xb1, 0xb2, 0xb5, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// chosenRow is the chosen row of a list (the save, friend or chapter shown)
// in 16×18, nine-sliced by 4: the #1E1E1F outline, a white frame, the lighter
// #6D6D6E face of the chosen slot and a two-row white bar along the bottom,
// so it reads apart from the buttons (#515453) and their hover (#585959).
func chosenRow() image.Image {
	const w, h = 16, 18
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			c := color.RGBA{0x6d, 0x6d, 0x6e, 255}
			switch {
			case x == 0 || y == 0 || x == w-1 || y == h-1:
				c = color.RGBA{0x1e, 0x1e, 0x1f, 255}
			case x == 1 || y == 1 || x == w-2 || y >= h-3:
				c = color.RGBA{255, 255, 255, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// solid is a 2×2 picture of one colour.
func solid(c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for x := range 2 {
		for y := range 2 {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// tint is a white picture in colour c, its alpha kept.
func tint(src image.Image, c color.NRGBA) image.Image {
	b := src.Bounds()
	img := image.NewNRGBA(b)
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			_, _, _, a := src.At(x, y).RGBA()
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, uint8(a >> 8)})
		}
	}
	return img
}

// frame is an 8×8 white edge thick pixels wide around a clear middle, drawn
// tinted and nine-sliced (frame*.json) at any size.
func frame(thick int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for x := range 8 {
		for y := range 8 {
			if min(x, y, 7-x, 7-y) < thick {
				img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
			}
		}
	}
	return img
}

// lighten is c with white laid over it at 20%, the Ore UI button's top and
// left line.
func lighten(c color.RGBA) color.RGBA {
	mix := func(v uint8) uint8 { return uint8(float64(v)*0.8 + 255*0.2 + 0.5) }
	return color.RGBA{mix(c.R), mix(c.G), mix(c.B), 255}
}

// flatFace is a state of a lobby button in 10×10, nine-sliced by 4
// (flat_*.json), an Ore UI button: the #1E1E1F outline, the face with a light
// top and left line and its edge colour on the right and bottom, and two rows
// of shadow under it. Pressed, the face drops two rows and the shadow goes,
// so its light top line stays inside the four row top slice.
func flatFace(face, edge, shadow color.RGBA, pressed bool) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	top, bottom := 1, 6
	if pressed {
		top, bottom = 3, 8
	}
	for x := range 10 {
		for y := range 10 {
			var c color.RGBA
			switch {
			case y < top-1:
			case x == 0 || x == 9 || y == top-1 || y == 9:
				c = color.RGBA{0x1e, 0x1e, 0x1f, 255}
			case y > bottom:
				c = shadow
			case x == 8 || y == bottom:
				c = edge
			case x == 1 || y == top:
				c = lighten(face)
			default:
				c = face
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// flat is a plain square, the highlight behind the small buttons of the control bar.
func flat(v uint8) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			img.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
		}
	}
	return img
}

// launcherBox is a button of the lobby's launcher menu: a translucent dark
// fill with a thin light edge and square corners.
func launcherBox(fill, edge color.NRGBA, thick int) image.Image {
	const n = 16
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for x := range n {
		for y := range n {
			d := min(x, y, n-1-x, n-1-y)
			switch {
			case d < thick:
				img.SetNRGBA(x, y, edge)
			default:
				img.SetNRGBA(x, y, fill)
			}
		}
	}
	return img
}

// disc is the ring of a radial menu: a dark translucent disc with a light
// edge, and the hub in the middle drawn lighter with an edge of its own.
func disc(size, hub int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	c := float64(size-1) / 2
	outer, inner := float64(size)/2, float64(hub)/2
	for x := range size {
		for y := range size {
			d := math.Hypot(float64(x)-c, float64(y)-c)
			switch {
			case d > outer:
			case d > outer-2:
				img.SetNRGBA(x, y, color.NRGBA{0x6d, 0x6d, 0x6e, 255})
			case d > inner:
				img.SetNRGBA(x, y, color.NRGBA{0x1e, 0x1e, 0x1f, 220})
			case d > inner-2:
				img.SetNRGBA(x, y, color.NRGBA{0x6d, 0x6d, 0x6e, 255})
			default:
				img.SetNRGBA(x, y, color.NRGBA{0x48, 0x49, 0x4a, 235})
			}
		}
	}
	return img
}

// questShape is a quest's shape on the quest canvas, white so the pack tints
// it: the whole shape (edge false) or its edge two pixels thick, drawn at
// 4x and averaged so the slopes are smooth.
func questShape(shape string, edge bool) image.Image {
	const size, ss = 18, 4
	inside := func(x, y, shrink float64) bool {
		r := float64(size)/2 - shrink
		switch shape {
		case "diamond":
			return math.Abs(x)+math.Abs(y) <= r
		case "circle":
			return math.Hypot(x, y) <= r-0.3
		}
		return math.Abs(x) <= r && math.Abs(y) <= r
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for px := range size {
		for py := range size {
			hits := 0
			for sx := range ss {
				for sy := range ss {
					x := float64(px) + (float64(sx)+0.5)/ss - float64(size)/2
					y := float64(py) + (float64(sy)+0.5)/ss - float64(size)/2
					if inside(x, y, 0) && (!edge || !inside(x, y, 2)) {
						hits++
					}
				}
			}
			if hits > 0 {
				img.SetNRGBA(px, py, color.NRGBA{255, 255, 255, uint8(255 * hits / (ss * ss))})
			}
		}
	}
	return img
}

func write(name string, img image.Image) {
	// What is there stays (the pictures may have been changed by hand);
	// run with -f to write everything again.
	if _, err := os.Stat(filepath.Join(dir, name+".png")); err == nil && !force {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, imgio.NRGBA(img)); err != nil {
		panic(err)
	}
}

// toastBox is the box of the HUD's quest panel in 12×12, nine-sliced by 4, like
// the advancement toast: a black outline with open corners, a grey line and a
// dark face.
func toastBox() image.Image {
	const n = 12
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for x := range n {
		for y := range n {
			edge := min(x, y, n-1-x, n-1-y)
			switch {
			case (x == 0 || x == n-1) && (y == 0 || y == n-1):
			case edge == 0:
				img.Set(x, y, color.NRGBA{0, 0, 0, 255})
			case edge == 1:
				img.Set(x, y, color.NRGBA{0x55, 0x55, 0x55, 255})
			default:
				img.Set(x, y, color.NRGBA{0x21, 0x21, 0x21, 255})
			}
		}
	}
	return img
}

// toastFrame is the frame of the quest panel's item: a black outline, a light
// edge at the top and left, a dark one at the bottom and right, a grey face.
func toastFrame() image.Image {
	const n = 20
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for x := range n {
		for y := range n {
			c := color.NRGBA{0x8b, 0x8b, 0x8b, 255}
			switch {
			case x == 0 || y == 0 || x == n-1 || y == n-1:
				c = color.NRGBA{0, 0, 0, 255}
			case x == n-2 || y == n-2:
				c = color.NRGBA{0x6e, 0x6e, 0x6e, 255}
			case x == 1 || y == 1:
				c = color.NRGBA{0xc6, 0xc6, 0xc6, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// sliced writes the picture name with its nine-slice description: base is its
// size and n the width of its edges.
func sliced(name string, img image.Image, n int) {
	write(name, img)
	b := img.Bounds()
	desc := fmt.Sprintf("{ \"base_size\": [ %d, %d ], \"nineslice_size\": %d }\n", b.Dx(), b.Dy(), n)
	if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(desc), 0o644); err != nil {
		panic(err)
	}
}

var force = len(os.Args) > 1 && os.Args[1] == "-f"

func main() {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	// the chosen slot of a row (the research or recipe shown): a gold frame,
	// so it does not read as a slot under the mouse
	write("slot_chosen", chosenBox(18))
	sliced("row_chosen", chosenRow(), 4)
	write("hover_flat", flat(0x58))
	write("press_flat", flat(0x2b))
	write("radial_disc", disc(320, 72))
	for _, s := range []string{"square", "diamond", "circle"} {
		write("quest_"+s, questShape(s, false))
		write("quest_"+s+"_edge", questShape(s, true))
	}
	// the HUD's quest panel (scoreboards.json sg_quest)
	sliced("quest_toast", toastBox(), 4)
	write("quest_frame", toastFrame())
	write("quest_track", solid(color.NRGBA{0x1e, 0x28, 0x14, 255}))
	write("quest_bar", solid(color.NRGBA{0x80, 0xff, 0x20, 255}))
	// A quest canvas cell names its pictures from its code (invui.QuestCode):
	// ql<flag><state> a line piece, qf<shape> a quest's fill, qe<shape><state>
	// its edge. States are open, done and locked; shapes square, diamond and
	// circle.
	lines := []color.NRGBA{{0x8c, 0x8d, 0x90, 255}, {0x9d, 0xdf, 0x77, 255}, {0x48, 0x49, 0x4a, 255}}
	edges := []color.NRGBA{{0xe6, 0xe8, 0xeb, 255}, {0x9d, 0xdf, 0x77, 255}, {0x6d, 0x6d, 0x6e, 255}}
	letter := func(n int) string { return invui.QuestDigits[n : n+1] }
	for st, c := range lines {
		write("ql"+letter(1)+letter(st), solid(c))
		write("ql"+letter(0)+letter(st), solid(color.NRGBA{}))
	}
	for sh, name := range []string{"square", "diamond", "circle"} {
		write("qf"+letter(sh)+"g", questShape(name, false))
		for st, c := range edges {
			write("qe"+letter(sh)+letter(st), tint(questShape(name, true), c))
		}
	}
	sliced("frame1", frame(1), 1)
	sliced("frame2", frame(2), 2)
	sliced("frame3", frame(3), 3)
	// Ore UI button kinds: General Dark, General, Colored and a dark pick.
	rgb := func(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }
	for _, s := range []struct {
		name                    string
		face, hover, pressed    color.RGBA
		edge, edgeHover, shadow color.RGBA
	}{
		{"lobby", rgb(0x515453), rgb(0x585959), rgb(0x373A39), rgb(0x636562), rgb(0x636562), rgb(0x373A39)},
		{"light", rgb(0xD0D1D5), rgb(0xB1B2B6), rgb(0xB1B2B6), rgb(0xE3E3E5), rgb(0xE3E3E5), rgb(0x59595B)},
		{"play", rgb(0x387E24), rgb(0x275B1A), rgb(0x1C4A12), rgb(0x50913D), rgb(0x6B935F), rgb(0x1D4D13)},
		{"pick", rgb(0x313233), rgb(0x48494A), rgb(0x2B2C2C), rgb(0x454647), rgb(0x6D6D6E), rgb(0x242425)},
	} {
		sliced("flat_"+s.name, flatFace(s.face, s.edge, s.shadow, false), 4)
		sliced("flat_"+s.name+"_hover", flatFace(s.hover, s.edgeHover, s.shadow, false), 4)
		sliced("flat_"+s.name+"_pressed", flatFace(s.pressed, s.edgeHover, s.shadow, true), 4)
	}

	// the lobby screens' buttons and windows: the Ore UI menu overlay with
	// the card outline
	sliced("launcher_button", launcherBox(color.NRGBA{0x31, 0x32, 0x33, 230}, color.NRGBA{0x6d, 0x6d, 0x6e, 255}, 1), 4)
}
