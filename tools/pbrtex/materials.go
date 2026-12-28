package main

import (
	"image/color"
	"regexp"
	"strings"
)

// Bedrock MER uses linear bytes. Smooth dielectrics reflect without
// borrowing the colour of the diffuse texture as metals do.
type mer [3]uint8

var (
	stone   = mer{0, 0, 215}
	wood    = mer{0, 0, 185}
	leaf    = mer{0, 0, 168}
	steel   = mer{208, 0, 112}
	brass   = mer{235, 0, 81}
	enamel  = mer{0, 0, 121}
	glass   = mer{0, 0, 32}
	crystal = mer{0, 0, 49}
	rubber  = mer{0, 0, 196}
	tier    = regexp.MustCompile("_t[0-9]+$")
)

func light(strength uint8) mer { return mer{0, strength, 65} }

// Coordinates are in a 16-unit face, relative to the current flipbook frame.
func material(name string, x, y int, c color.NRGBA) mer {
	r, g, b := int(c.R), int(c.G), int(c.B)
	hi, lo := max(r, g, b), min(r, g, b)
	vivid := hi-lo > 40
	centre := x >= 2 && x < 14 && y >= 2 && y < 14
	is := func(prefix string) bool { return strings.HasPrefix(name, prefix) }
	switch {
	case is("compressed_sand"), name == "dust":
		return mer{0, 0, 244}
	case is("compressed_dirt"), name == "barrel_compost":
		return mer{0, 0, 234}
	case is("compressed_"), is("crushed_"), name == "barrel_cobble", name == "barrel_stone":
		return stone
	case name == "barrel_lava":
		return light(uint8(85 + g/2))
	case name == "barrel_water":
		return mer{0, 0, 20}
	case name == "barrel_witch_water":
		return mer{0, 18, 29}
	case is("infest"):
		return mer{0, 0, 209}
	case strings.HasSuffix(name, "_ore"):
		// The host rock is already blue-grey on tin and very dark on lead.
		switch name {
		case "lead_ore":
			if b-r > 17 {
				return mer{190, 0, 143}
			}
		case "nickel_ore":
			if r-b > 23 {
				return mer{224, 0, 100}
			}
		case "silver_ore":
			if g > 144 {
				return mer{248, 0, 65}
			}
		case "tin_ore":
			if g-r > 26 || g > 200 {
				return mer{211, 0, 95}
			}
		}
		return stone
	case is("plant_"):
		if is("plant_flower") || (y >= 8 && strings.HasSuffix(name, "_1")) || y >= 9 || x < 3 || x > 12 {
			return leaf
		}
		switch {
		case is("plant_ore_gold"), is("plant_ore_copper"):
			return brass
		case is("plant_ore_"):
			return steel
		case is("plant_gem_coal"):
			return stone
		case is("plant_gem_redstone"):
			return light(26)
		default:
			return crystal
		}
	case is("sieve_mesh_"):
		switch name {
		case "sieve_mesh_string":
			return mer{0, 0, 225}
		case "sieve_mesh_diamond":
			return crystal
		case "sieve_mesh_gold":
			return brass
		case "sieve_mesh_iron":
			return steel
		case "sieve_mesh_netherite":
			return mer{205, 0, 139}
		default:
			return stone
		}
	case is("sieve"), is("drawer_front"), name == "drawer_side":
		return wood
	case is("auto_sieve"), is("magic_sieve"):
		if b > g+18 && b > 110 {
			return light(64)
		}
		if hi-lo < 20 && hi > 60 {
			return steel
		}
		return wood
	case is("flask_"):
		// The bottle sprite includes the dark backing of the laboratory.
		if r == 16 && g == 37 && b == 44 {
			return enamel
		}
		bottle, on := strings.CutSuffix(name, "_on")
		fill := int(bottle[len(bottle)-1] - '0')
		if on && y >= 12-fill && y <= 11 && x >= 5 && x <= 10 && vivid && hi > 100 {
			return light(58)
		}
		return glass
	case is("elevator_"):
		if strings.HasSuffix(name, "_up") && x >= 5 && x <= 10 {
			if y >= 6 && y <= 9 && g > r+35 {
				return light(30)
			}
			if lo > 225 && (y <= 4 || y >= 11) {
				return light(42)
			}
		}
		return enamel
	case is("conduit_"):
		if is("conduit_energy") && hi > 145 && hi-lo > 85 {
			return light(45)
		}
		if is("conduit_item") && vivid {
			return mer{0, 16, 72}
		}
		if is("conduit_fluid") && b > r+15 {
			return glass
		}
		if hi < 50 {
			return rubber
		}
		return steel
	case is("net_"), is("pattern_encoder"), is("disk_drive"):
		if !strings.HasSuffix(name, "_border") && (b > r+35 || g > r+35) && hi > 95 {
			return light(uint8(22 + hi/4))
		}
		if hi < 48 {
			return rubber
		}
		return steel
	case is("research_table"), is("tinker_table"), is("auto_crafter"), is("tree_feller"):
		if name == "research_table_desk" {
			return mer{0, 0, 220}
		}
		if hi-lo < 27 && hi > 65 {
			return steel
		}
		if b > r+16 || g > r+24 {
			if is("auto_crafter") && hi > 145 {
				return light(52)
			}
			return crystal
		}
		return wood
	case is("relic_table"), is("essence_collector"), is("mob_simulator"):
		if centre && b > g+38 && r > 75 {
			if strings.Contains(name, "_on") {
				return light(120)
			}
			return light(58)
		}
		if r > b+40 {
			return brass
		}
		if is("mob_simulator") {
			return steel
		}
		return enamel
	}
	on := strings.HasSuffix(name, "_on")
	// Keep tier-coloured corner bolts out of the light masks.
	if centre {
		switch {
		case is("fluid_tank") && b > r+12 && g > r+12:
			return glass
		case is("solar_generator_up") && b > r+20:
			return mer{0, 0, 47}
		case is("energy_cell_side") && g > r+35:
			return light(uint8(g / 3))
		case is("energy_cell_up") && r > 200 && g > 150:
			return light(52)
		case is("laboratory_front_on") && y == 13 && (x == 7 || x == 8):
			return light(102)
		case is("lava_generator") && r > g+65 && g > b+10 && b < 55:
			if on {
				return light(164)
			}
			return light(62)
		case is("generator_side_on") && r > 160 && r > b+60:
			return light(178)
		case is("electric_furnace_front_on"), is("crucible_front_on"), is("alloy_smelter_front_on"):
			if r > 145 && r > b+55 {
				return light(132)
			}
		case is("laboratory_front"), is("ore_washer"), is("hydro_generator"):
			if b > r+30 || g > r+40 {
				if on && hi > 165 {
					return light(41)
				}
				return glass
			}
		case on && (is("auto_miner") || is("solar_generator") || is("item_vacuum")) && hi > 170 && vivid:
			return light(77)
		case is("harvester") && g > r+12:
			return leaf
		case strings.HasSuffix(name, "_back") && vivid && hi > 135:
			return light(34)
		}
	}
	if is("crucible") {
		return stone
	}
	if is("harvester") && r > b+38 {
		return wood
	}
	if hi < 46 {
		return rubber
	}
	if r > b+48 && r > g+20 {
		return brass
	}
	if vivid {
		return enamel
	}
	return steel
}
