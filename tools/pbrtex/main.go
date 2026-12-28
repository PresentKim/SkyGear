// Command pbrtex generates Bedrock texture sets from the terrain atlas.
// Run go run ./tools/pbrtex after updating or deduplicating block art.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

const pack = "assets/resourcepack/skygear"

type textureSet struct {
	Color  string `json:"color"`
	MER    any    `json:"metalness_emissive_roughness"`
	Height string `json:"heightmap,omitempty"`
}
type document struct {
	Version string     `json:"format_version"`
	Set     textureSet `json:"minecraft:texture_set"`
}

type output struct {
	files  map[string][]byte
	layers map[string]string
}

// Share identical layers across machine tiers, colours and crop variants.
func (o output) layer(name string, im image.Image) string {
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		panic(err)
	}
	if prev, ok := o.layers[buf.String()]; ok {
		return prev
	}
	o.layers[buf.String()] = name
	o.files[name+".png"] = buf.Bytes()
	return name
}

func (o output) generate(name string, src *image.NRGBA) {
	base := tier.ReplaceAllString(name, "")
	bounds := src.Bounds()
	w := bounds.Dx()
	if bounds.Dy()%w != 0 {
		panic("invalid frame size: " + name)
	}
	m := image.NewRGBA(bounds)
	h := image.NewGray(bounds)
	materials := map[mer]bool{}
	relief := false
	for y := range bounds.Dy() {
		for x := range w {
			c := src.NRGBAAt(x, y)
			v := mer{0, 0, 255}
			height := 128
			if c.A != 0 {
				v = material(base, x*16/w, (y%w)*16/w, c)
				materials[v] = true
				// Shallow relief for rough surfaces only. Keep painted highlights,
				// glass and moving parts flat to avoid shimmering between frames.
				if bounds.Dy() == w && (v == wood || v == stone || strings.HasSuffix(base, "_ore") || strings.HasPrefix(base, "compressed_")) {
					luminance := (int(c.R) + 2*int(c.G) + int(c.B)) / 4
					height = 120 + 2*(luminance/32)
					if v[0] > 0 {
						height = 138
					}
					relief = true
				}
			}
			m.SetRGBA(x, y, color.RGBA{v[0], v[1], v[2], 255})
			h.SetGray(x, y, color.Gray{uint8(height)})
		}
	}
	set := textureSet{Color: name}
	if len(materials) == 1 {
		for v := range materials {
			set.MER = v
		}
	} else {
		set.MER = o.layer(name+"_mer", m)
	}
	if relief {
		set.Height = o.layer(name+"_height", h)
	}
	data, err := json.MarshalIndent(document{"1.16.100", set}, "", "  ")
	if err != nil {
		panic(err)
	}
	o.files[name+".texture_set.json"] = append(data, '\n')
}

func build(root string) output {
	var atlas struct {
		Data map[string]struct{ Textures string } `json:"texture_data"`
	}
	b, err := os.ReadFile(filepath.Join(root, "textures/terrain_texture.json"))
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(b, &atlas); err != nil {
		panic(err)
	}
	var names []string
	for _, e := range atlas.Data {
		if strings.HasPrefix(e.Textures, "textures/blocks/") {
			names = append(names, filepath.Base(e.Textures))
		}
	}
	slices.Sort(names)
	o := output{map[string][]byte{}, map[string]string{}}
	for _, name := range slices.Compact(names) {
		path := filepath.Join(root, "textures/blocks", name+".png")
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		} // vanilla atlas references
		o.generate(name, imgio.NRGBA(imgio.Load(path)))
	}
	return o
}

func main() {
	out := build(pack)
	for name, b := range out.files {
		if err := os.WriteFile(filepath.Join(pack, "textures/blocks", name), b, 0644); err != nil {
			panic(err)
		}
	}
	fmt.Printf("%d texture sets, %d shared PNG layers\n", len(out.files)-len(out.layers), len(out.layers))
}
