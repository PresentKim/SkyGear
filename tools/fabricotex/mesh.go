package main

import (
	"image"
	"path/filepath"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

// Diamond's stepped corners and notched edges are common to every item.
// Ink indices use each tier's palette. Dots leave the weave visible.
var inventoryTrim = [16]string{
	"..04........40..",
	".07.1..23..1.70.",
	"075..........670",
	"0..............0",
	".4............2.",
	".3............4.",
	"0..............0",
	".2............3.",
	".3............2.",
	"0..............0",
	".4............3.",
	".3............2.",
	"0..............0",
	"056..........530",
	".03.4..12..2.20.",
	"..04........40..",
}

// Each tier supplies only the strands. Ink 0 is opaque.
type meshArt struct {
	tier string
	ink  [8]uint32
	rows [16]string
}

var meshes = []meshArt{
	// Linen: alternating twists and cinched knots.
	{"string", [8]uint32{0x584438, 0x81684f, 0xa98b68, 0xc6ae89, 0xd9c9a8, 0xf0e3c7, 0xfff8e4, 0xfffef5}, [16]string{
		"................",
		"...3..3..3..3...",
		"...4..5..4..4...",
		".45635624653735.",
		"...4..5..3..4...",
		"...5..4..5..3...",
		".35246735624653.",
		"...4..3..5..4...",
		"...3..5..4..5...",
		".35624673562465.",
		"...5..4..5..3...",
		"...4..5..3..5...",
		".46735624653752.",
		"...2..4..5..3...",
		"...5..5..5..5...",
		"................",
	}},
	// Flint: chipped stone and irregular cool facets over charcoal.
	{"flint", [8]uint32{0x161722, 0x242531, 0x343743, 0x494d5d, 0x5e6577, 0x80869a, 0xa7adbd, 0xd1d1d3}, [16]string{
		"................",
		"...5..6..3..1...",
		"...2..4..2..3...",
		".35641354263524.",
		"...2..1..4..2...",
		"...4..3..2..3...",
		".42361524135632.",
		"...1..3..4..1...",
		"...3..2..1..4...",
		".52413652342153.",
		"...4..1..3..2...",
		"...2..4..2..4...",
		".45326341652431.",
		"...1..2..3..2...",
		"...2..1..1..3...",
		"................",
	}},
	// Iron: bright junctions and broad diagonal reflections.
	{"iron", [8]uint32{0x282934, 0x40434f, 0x626978, 0x828d99, 0xa3aeb6, 0xc1cbd0, 0xe2e6e4, 0xffffff}, [16]string{
		"................",
		"...4..5..6..4...",
		"...3..3..5..3...",
		".43654654765643.",
		"...3..4..5..3...",
		"...4..5..4..3...",
		".43654765654643.",
		"...4..5..3..3...",
		"...5..4..3..4...",
		".45765654643653.",
		"...4..3..3..4...",
		"...3..3..4..5...",
		".43654643653763.",
		"...2..2..3..2...",
		"...2..3..3..2...",
		"................",
	}},
	// Gold: burnished crossings, dark undercuts and a hot band of light.
	{"gold", [8]uint32{0x562819, 0x88401b, 0xb7601e, 0xdb8922, 0xf6ae28, 0xffd552, 0xffec8c, 0xfffaca}, [16]string{
		"................",
		"...5..6..6..6...",
		"...2..3..4..5...",
		".52656767656523.",
		"...3..5..4..2...",
		"...4..5..3..2...",
		".56767656523563.",
		"...5..4..2..4...",
		"...4..3..3..5...",
		".46565523564763.",
		"...3..2..4..5...",
		"...2..3..5..3...",
		".65523564765523.",
		"...2..2..4..5...",
		"...2..5..4..2...",
		"................",
	}},
	// Diamond: stepped gem corners and alternating blue and mint facets.
	{"diamond", [8]uint32{0x103442, 0x0e556a, 0x0b7e90, 0x13adb1, 0x26d8cc, 0x61f1dd, 0xabfdee, 0xf1ffff}, [16]string{
		"................",
		"...6..6..5..6...",
		"...3..2..4..5...",
		".53724635724635.",
		"...2..5..2..4...",
		"...4..3..5..2...",
		".62635724635724.",
		"...5..2..4..5...",
		"...3..5..2..3...",
		".54724635724635.",
		"...2..4..5..2...",
		"...5..2..3..4...",
		".43635724635724.",
		"...3..3..2..4...",
		"...2..3..5..3...",
		"................",
	}},
	// Netherite: dark forged strips, plum bevels and copper locking pins.
	{"netherite", [8]uint32{0x19161e, 0x2d2531, 0x423643, 0x584956, 0x766371, 0x9f8c95, 0xb46947, 0xf0b174}, [16]string{
		"................",
		"...4..3..3..4...",
		"...2..2..2..2...",
		".43743534534743.",
		"...2..1..2..1...",
		"...3..3..3..3...",
		".13534643643531.",
		"...2..2..2..2...",
		"...3..3..3..3...",
		".13534643643531.",
		"...2..1..2..1...",
		"...3..3..3..3...",
		".43743534534743.",
		"...2..2..2..2...",
		"...3..2..2..3...",
		"................",
	}},
}

func (m meshArt) render(rods []element) (icon, installed *image.RGBA) {
	icon = image.NewRGBA(image.Rect(0, 0, 16, 16))
	installed = image.NewRGBA(icon.Bounds())
	for y, row := range m.rows {
		if len(row) != 16 {
			panic(m.tier + " invalid width: " + row)
		}
		for x, c := range row {
			if trim := inventoryTrim[y][x]; trim != '.' {
				if c != '.' {
					panic(m.tier + " trim overlaps a strand")
				}
				icon.SetRGBA(x, y, rgb(m.ink[trim-'0']))
			}
			if c != '.' {
				icon.SetRGBA(x, y, rgb(m.ink[c-'0']))
			}
		}
	}
	for _, r := range rods {
		lo, hi := rodSpan(r)
		for i := lo; i <= hi; i++ {
			x, y := rodPixel(r), i
			if !along(r) {
				x, y = y, x
			}
			pixel := icon.RGBAAt(x, y)
			if pixel.A != 255 {
				panic(m.tier + " has an unpainted strand")
			}
			installed.SetRGBA(x, y, pixel)
		}
	}
	return
}

func writeTextures(pack string, rods []element) {
	tex := filepath.Join(pack, "textures")
	imgio.Save(filepath.Join(tex, "blocks/sieve_nomesh.png"), image.NewRGBA(image.Rect(0, 0, 16, 16)))
	for _, m := range meshes {
		icon, installed := m.render(rods)
		imgio.Save(filepath.Join(tex, "blocks/sieve_mesh_"+m.tier+".png"), installed)
		imgio.Save(filepath.Join(tex, "items/mesh_"+m.tier+".png"), icon)
	}
}
