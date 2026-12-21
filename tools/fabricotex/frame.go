package main

import (
	"image"
	"path/filepath"
	"strings"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

// One atlas per machine. All coordinates are native 16-unit block texels.
// 0..5 on rows 4..9 are the clasp. Keep it legible from all four sides.
var skins = []struct {
	name    string
	palette [16]uint32
	badge   [6]string
	rail    [4]string
}{
	{"sieve", [16]uint32{0x34231c, 0x503321, 0x704629, 0x8b5d33, 0xa77740, 0xc18e50, 0xdaa867, 0xeac584, 0x443427, 0x735637, 0xa2794c, 0xdda968, 0x917148, 0xc6a16c, 0xf2d69c, 0xffefbe},
		[6]string{"123321", "2e33d2", "34ed43", "24de42", "2d33e2", "011110"},
		[4]string{"667665566766", "455443455444", "343344333433", "112211121121"}},
	{"auto_sieve", [16]uint32{0x201d20, 0x362727, 0x50352a, 0x694733, 0x875c3b, 0x996945, 0xb98758, 0xcd9b66, 0x29282a, 0x444245, 0x696862, 0xaaa89c, 0x915023, 0xd48432, 0xffbb50, 0xffe9a6},
		[6]string{"89ee98", "9eddc9", "edbadc", "dda8cc", "9dccd9", "88cc88"},
		[4]string{"babaaaaaabab", "954434454459", "a4332233344a", "898888888898"}},
	{"magic_sieve", [16]uint32{0x1c152a, 0x321e38, 0x452b38, 0x603e44, 0x815554, 0x9c6b60, 0xb6816e, 0xd5987d, 0x402437, 0x885036, 0xd08a44, 0xf9cc6c, 0x68399c, 0xaa66df, 0xe3aeff, 0xfff5ff},
		[6]string{"08aa80", "8bdda8", "acfeda", "adeeca", "8aca98", "008800"},
		[4]string{"ba999aa999ab", "435434443534", "3d32233223d3", "891111111198"}},
}

func writeFrames(pack string) {
	for _, s := range skins {
		rows := []string{
			s.rail[0] + "bab9", s.rail[1] + "9ba8", s.rail[2] + "9aa8", s.rail[3] + "8888",
			s.badge[0] + "3423aa9866", s.badge[1] + "45239ba844",
			s.badge[2] + "44239aa833", s.badge[3] + "3523888833",
			s.badge[4] + "4532565434", s.badge[5] + "2312344323",
			"aba6567665656656", "9983434454343443", "8881221212211121",
			"aba5645656454aba", "9a943423334439a9", "8981211121111898",
		}
		img := image.NewRGBA(image.Rect(0, 0, 16, 16))
		for y, row := range rows {
			if len(row) != 16 {
				panic(row)
			}
			for x, ch := range row {
				if x == 15 && y < 12 {
					ch = rune("656676565665"[y])
				}
				img.SetRGBA(x, y, rgb(s.palette[strings.IndexRune("0123456789abcdef", ch)]))
			}
		}
		imgio.Save(filepath.Join(pack, "textures/blocks/"+s.name+".png"), img)
	}
}

func frameCubes() []cubeJSON {
	var out []cubeJSON
	// Rotate identical rails and clasps into the four walls. The channel
	// inside each lip stays 14 units wide for the original 13.8-unit load.
	for turn := 0; turn < 4; turn++ {
		part := func(x, y, z, w, h, d float64, u, v, topU, topV float64) {
			for i := 0; i < turn; i++ {
				x, z, w, d = 16-z-d, x, d, w
			}
			box := cube([3]float64{x, y, z}, [3]float64{x + w, y + h, z + d}, []string{"up", "down", "north", "south", "east", "west"}, func(f string) face {
				if f == "up" || f == "down" {
					if d > w {
						return face{UV: [2]float64{15, 0}, Size: [2]float64{w, d}}
					}
					return face{UV: [2]float64{topU, topV}, Size: [2]float64{w, d}}
				}
				width := w
				if f == "east" || f == "west" {
					width = d
				}
				return face{UV: [2]float64{u, v}, Size: [2]float64{width, h}}
			})
			out = append(out, box)
		}
		part(0, 0, 0, 3, 2, 3, 0, 13, 0, 13) // broad shoe
		part(0, 2, 0, 2, 6, 2, 6, 4, 6, 4)
		part(0, 8, 0, 2, 4, 2, 12, 0, 10, 4)
		part(2, 8, .25, 12, 4, .75, 0, 0, 3, 10)
		part(2, 6, .25, 12, 2, 1, 3, 10, 3, 10)
		part(5, 5, 0, 6, 6, .25, 0, 4, 10, 4)
	}
	return out
}
