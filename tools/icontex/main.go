// Command icontex writes the small button icons of the menus, the chest
// windows and the network terminal from the pixel grids below, so they share
// one style:
//
//   - bold icons (form buttons, slot locks, the stopped machine): 16×16, the
//     shape centred in 14×14 with a 1px #1E1E1F outline and three tones lit
//     from the top left. Colour only carries meaning: green accepts or
//     enters, red declines, leaves or blocks, gold locks.
//   - thin icons (the control bar, the pagers, the terminal and filter
//     buttons): the game font's look, 1px white lines with a shadow of a
//     quarter of the colour one pixel down and right.
//   - quick icons (the take all and put all bar, ui/sg_quick.json): 12×12
//     white without a shadow, the bar tints them.
//
// The leave icon is the enter icon's stone gate with the arrow turned red and
// pointing out, so it reads icon_enter.png.
// Run it from the repository root: go run ./tools/icontex writes them all.
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/presentkim/skygear/tools/internal/imgio"
)

const (
	packUI    = "assets/resourcepack/skygear/textures/ui/sg"
	packItems = "assets/resourcepack/skygear/textures/items"
	sguiUI    = "assets/resourcepack/sgui/textures/ui/sg"
)

func hex(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

var outline = hex(0x1E1E1F)

// ramps are the three tones of a bold icon's colour letters: light on the
// top and left edge, dark on the bottom and right edge, mid inside.
var ramps = map[rune][3]color.NRGBA{
	'W': {hex(0xFFFFFF), hex(0xE6E8EB), hex(0xA9AAAD)}, // white
	'G': {hex(0x9DDF77), hex(0x5CB23A), hex(0x2F6B1E)}, // green
	'R': {hex(0xF27A6E), hex(0xD23C32), hex(0x8E2222)}, // red
	'Y': {hex(0xFFE680), hex(0xF2B42A), hex(0xB5730F)}, // gold
	'M': {hex(0xE3E4E8), hex(0xA5A7AB), hex(0x636468)}, // metal
	'P': {hex(0xFFFFFF), hex(0xE9E4D8), hex(0xB8AE98)}, // paper
	'O': {hex(0xC8925A), hex(0x9C6B3C), hex(0x6B4524)}, // wood
	'S': {hex(0xF7D2AA), hex(0xE0AC7E), hex(0xB07C52)}, // skin
	'H': {hex(0x7A5230), hex(0x5C3A20), hex(0x3E2614)}, // hair
	'B': {hex(0x7FB2FF), hex(0x3C78D8), hex(0x24509A)}, // blue
	'C': {hex(0x7FE0D2), hex(0x2FA897), hex(0x1B6F63)}, // cyan
}

// fixed are letters of one colour whatever their place.
var fixed = map[rune]color.NRGBA{
	'd': hex(0xB8AE98), // paper fold
	'k': hex(0x1E1E1F), // keyhole
	's': hex(0x636468), // bin grooves
	'p': hex(0xB5730F), // ticket perforation
	'r': hex(0xD23C32), // red seal, crown gem
	'b': hex(0x3C78D8), // blue gem
	'a': hex(0xE3E4E8), // cube top
	'm': hex(0xA5A7AB), // cube left
	'c': hex(0x636468), // cube right
}

// bold draws a bold icon from rows of colour letters ('.' is clear).
func bold(rows ...string) *image.NRGBA {
	h, w := len(rows), 0
	for _, r := range rows {
		w = max(w, len(r))
	}
	at := func(x, y int) bool {
		return y >= 0 && y < h && x >= 0 && x < len(rows[y]) && rows[y][x] != '.'
	}
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	ox, oy := (16-w)/2, (16-h)/2
	for y, r := range rows {
		for x, c := range r {
			if c == '.' {
				continue
			}
			col, ok := fixed[c]
			if !ok {
				t := ramps[c]
				switch {
				case !at(x, y-1) || !at(x-1, y):
					col = t[0]
				case !at(x, y+1) || !at(x+1, y):
					col = t[2]
				default:
					col = t[1]
				}
			}
			img.SetNRGBA(ox+x, oy+y, col)
		}
	}
	return outlined(img)
}

// outlined rings every clear pixel next to the shape with the outline colour.
func outlined(img *image.NRGBA) *image.NRGBA {
	b := img.Bounds()
	src := image.NewNRGBA(b)
	copy(src.Pix, img.Pix)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if src.NRGBAAt(x, y).A != 0 {
				continue
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				p := image.Pt(x+d[0], y+d[1])
				if !p.In(b) {
					continue
				}
				if c := src.NRGBAAt(p.X, p.Y); c.A != 0 && c != outline {
					img.SetNRGBA(x, y, outline)
					break
				}
			}
		}
	}
	return img
}

// thin draws a game font style icon of size from rows of '#' in colour c,
// with the font's shadow (a quarter of c, one pixel down and right) when
// shadow is set.
func thin(size int, c color.NRGBA, shadow bool, rows ...string) *image.NRGBA {
	h, w := len(rows), len(rows[0])
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	sh := 0
	if shadow {
		sh = 1
	}
	ox, oy := (size-w-sh)/2, (size-h-sh)/2
	if shadow && (size-w-sh)%2 == 1 {
		ox++ // the odd pixel goes left of the glyph, its shadow fills the right
	}
	plot := func(d int, col color.NRGBA) {
		for y, r := range rows {
			for x, ch := range r {
				if ch == '#' {
					img.SetNRGBA(ox+x+d, oy+y+d, col)
				}
			}
		}
	}
	if shadow {
		plot(1, color.NRGBA{c.R / 4, c.G / 4, c.B / 4, 255})
	}
	plot(0, c)
	return img
}

// mirror flips rows left to right.
func mirror(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		b := []byte(r)
		for l, h := 0, len(b)-1; l < h; l, h = l+1, h-1 {
			b[l], b[h] = b[h], b[l]
		}
		out[i] = string(b)
	}
	return out
}

// turn rotates rows a quarter turn clockwise.
func turn(rows []string) []string {
	h, w := len(rows), len(rows[0])
	out := make([]string, w)
	for x := range w {
		var sb strings.Builder
		for y := h - 1; y >= 0; y-- {
			sb.WriteByte(rows[y][x])
		}
		out[x] = sb.String()
	}
	return out
}

// faint draws the hint of an empty slot: 1px lines in the slot hint colour.
func faint(rows ...string) *image.NRGBA {
	return thin(16, color.NRGBA{200, 202, 210, 190}, false, rows...)
}

// leave turns the enter icon's arrow into a red one pointing out of the
// gate: the arrow's pixels are filled with the gate behind them, then
// drawn again upside down in red, tone for tone.
func leave(enter image.Image) *image.NRGBA {
	src := imgio.NRGBA(enter)
	img := image.NewNRGBA(src.Bounds())
	copy(img.Pix, src.Pix)
	spans := map[int][2]int{4: {7, 8}, 5: {6, 9}, 6: {5, 10}, 7: {4, 11}, 8: {4, 11}}
	for y := 9; y <= 13; y++ {
		spans[y] = [2]int{6, 9}
	}
	red := map[byte]color.NRGBA{'g': hex(0x7A1616), 'L': hex(0xE84034), 'W': hex(0xFF9C88), 'w': hex(0xFF7A66)}
	tone := func(c color.NRGBA) byte {
		switch {
		case min(c.R, c.G, c.B) > 200:
			return 'W'
		case int(c.G) > int(c.R)+40 && c.G > 200:
			return 'L'
		case c.R > 180 && c.G > 180:
			return 'w'
		}
		return 'g'
	}
	for y, s := range spans {
		for x := s[0]; x <= s[1]; x++ {
			switch {
			case x >= 5 && x <= 10 && y <= 12:
				if (x+y)%2 == 1 {
					img.SetNRGBA(x, y, src.NRGBAAt(5, 4))
				} else {
					img.SetNRGBA(x, y, src.NRGBAAt(10, 4))
				}
			case y == 13:
				img.SetNRGBA(x, y, src.NRGBAAt(5, 13))
			default:
				img.SetNRGBA(x, y, src.NRGBAAt(x, 9))
			}
		}
	}
	for y, s := range spans {
		for x := s[0]; x <= s[1]; x++ {
			img.SetNRGBA(x, 17-y, red[tone(src.NRGBAAt(x, y))])
		}
	}
	return img
}

func write(dir, name string, img image.Image) {
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, imgio.NRGBA(img)); err != nil {
		panic(err)
	}
}

// Bold shapes.
var (
	accept  = []string{"..........GG", ".........GGG", "........GGG.", ".......GGG..", "GG....GGG...", "GGG..GGG....", ".GGGGGG.....", "..GGGG......", "...GG......."}
	decline = []string{"RR......RR", "RRR....RRR", ".RRR..RRR.", "..RRRRRR..", "...RRRR...", "...RRRR...", "..RRRRRR..", ".RRR..RRR.", "RRR....RRR", "RR......RR"}
	locked  = []string{"..MMMMM..", ".MM...MM.", ".M.....M.", ".M.....M.", "YYYYYYYYY", "YYYYYYYYY", "YYYYkYYYY", "YYYYkYYYY", "YYYYYYYYY", "YYYYYYYYY"}
	blocked = []string{"....RRRR....", "..RRRRRRRR..", ".RRR....RRR.", ".RR....RRRR.", "RR....RRR.RR", "RR...RRR..RR", "RR..RRR...RR", "RR.RRR....RR", ".RRRR....RR.", ".RRR....RRR.", "..RRRRRRRR..", "....RRRR...."}
	back    = []string{".....WW", "....WWW", "...WWW.", "..WWW..", ".WWW...", ".WWW...", "..WWW..", "...WWW.", "....WWW", ".....WW"}
	help    = []string{"..WWWWW..", ".WWWWWWW.", "WWW...WWW", "WW.....WW", ".......WW", "......WWW", "....WWWW.", "...WWW...", "...WW....", ".........", "...WW....", "...WW...."}
	mail    = []string{"PPPPPPPPPPPP", "PdPPPPPPPPdP", "PPdPPPPPPdPP", "PPPdPPPPdPPP", "PPPPdRRdPPPP", "PPPPPRRPPPPP", "PPPPPPPPPPPP", "PPPPPPPPPPPP", "PPPPPPPPPPPP"}
	key     = []string{"..YYYY........", ".YYYYYY.......", "YYY..YYY......", "YY....YYYYYYYY", "YY....YYYYYYYY", "YYY..YYY...Y.Y", ".YYYYYY....Y.Y", "..YYYY........"}
	person  = []string{"...HHHH...", "..HHHHHH..", "..SSSSSS..", "..SSSSSS..", "...SSSS...", "..........", ".BBBBBBBB.", "BBBBBBBBBB", "BBBBBBBBBB", "BBBBBBBBBB"}
	people  = []string{".HHHH...HHHH.", ".HHHH...HHHH.", ".SSSS...SSSS.", ".SSSS...SSSS.", ".............", "BBBBBB.CCCCCC", "BBBBBB.CCCCCC", "BBBBBB.CCCCCC", "BBBBBB.CCCCCC"}
	addUser = []string{".HHHHH........", ".HHHHH........", ".SSSSS........", ".SSSSS....GG..", "..SSS.....GG..", "........GGGGGG", "BBBBBBB.GGGGGG", "BBBBBBB...GG..", "BBBBBBB...GG..", "BBBBBBB......."}
	kick    = []string{".HHHHH........", ".HHHHH........", ".SSSSS........", ".SSSSS........", "..SSS......R..", "...........RR.", "BBBBBBB.RRRRRR", "BBBBBBB.RRRRRR", "BBBBBBB....RR.", "BBBBBBB....R.."}
	invite  = []string{"YYYYpYYYYYYYYY", "YYYYYYYYYYYYYY", "YYYYpYYYYYYYYY", ".YYYYYYYrrYYY.", ".YYYpYYYrrYYY.", "YYYYYYYYYYYYYY", "YYYYpYYYYYYYYY", "YYYYYYYYYYYYYY"}
	crown   = []string{"Y.....YY.....Y", "YY...YYYY...YY", "YYY.YYYYYY.YYY", "YYYYYYYYYYYYYY", "YYYrYYbbYYrYYY", "YYYYYYbbYYYYYY", "YYYYYYYYYYYYYY"}
	cube    = []string{"......aa......", "....aaaaaa....", "..aaaaaaaaaa..", "aaaaaaaaaaaaaa", "mmaaaaaaaaaacc", "mmmmaaaaaacccc", "mmmmmmaacccccc", "mmmmmmmccccccc", "mmmmmmmccccccc", "mmmmmmmccccccc", "mmmmmmmccccccc", "..mmmmmccccc..", "....mmmccc....", "......mc......"}
	bin     = []string{"....MMMMM....", "MMMMMMMMMMMMM", "MMMMMMMMMMMMM", ".............", ".MMsMMsMMsMM.", ".MMsMMsMMsMM.", ".MMsMMsMMsMM.", ".MMsMMsMMsMM.", ".MMsMMsMMsMM.", ".MMsMMsMMsMM.", ".MMMMMMMMMMM."}
	lens    = []string{"..MMMM.....", ".MCCCCM....", "MCCCCCCM...", "MCCCCCCM...", "MCCCCCCM...", "MCCCCCCM...", ".MCCCCM....", "..MMMMOO...", "......OOO..", ".......OOO.", "........OO."}
	// the codex's favourite button: a gold star on, a grey one off
	star = []string{"......Y......", ".....YYY.....", ".....YYY.....", "....YYYYY....", "YYYYYYYYYYYYY", ".YYYYYYYYYYY.", "..YYYYYYYYY..", "...YYYYYYY...", "...YYYYYYY...", "..YYYYYYYYY..", "..YYYY.YYYY..", ".YYY.....YYY.", ".Y.........Y."}
	// the lobby's small chevrons, drawn at 8×8 on its 14×14 buttons
	lobbyBack = []string{"..WW", ".WW.", "WW..", "WW..", ".WW.", "..WW"}
)

// Thin shapes.
var (
	chevron   = []string{"...#", "..#.", ".#..", "#...", ".#..", "..#.", "...#"}
	pageLeft  = []string{"...#...", "..#....", ".#.....", "#######", ".#.....", "..#....", "...#..."}
	info      = []string{".###.", "#...#", "....#", "...#.", "..#..", ".....", "..#.."}
	search    = []string{".###...", "#...#..", "#...#..", "#...#..", ".###...", "....#..", ".....#.", "......#"}
	sort      = []string{"#######", ".......", "#####..", ".......", "###....", ".......", "#......"}
	grid      = []string{"#######", "#.#.#.#", "#######", "#.#.#.#", "#######", "#.#.#.#", "#######"}
	tasks     = []string{"#.#####", ".......", "#.#####", ".......", "#.#####", ".......", "#.#####"}
	book      = []string{".######", "#.#...#", "#.#...#", "#.#...#", "#.#...#", "#.#####", "#......", ".######"}
	putAll    = []string{"...#...", "...#...", ".#.#.#.", "..###..", "...#...", ".......", "#.....#", "#######"}
	takeAll   = []string{"...#...", "..###..", ".#.#.#.", "...#...", "...#...", ".......", "#.....#", "#######"}
	putMatch  = []string{"#######", ".#####.", "..###..", "...#...", "...#...", ".......", "#.....#", "#######"}
	takeMatch = []string{"...#...", "...#...", "..###..", ".#####.", "#######", ".......", "#.....#", "#######"}
	allow     = []string{"......#", ".....#.", "#...#..", ".#.#...", "..#...."}
	deny      = []string{"#...#", ".#.#.", "..#..", ".#.#.", "#...#"}
	slotLock  = []string{"..#####..", ".#.....#.", ".#.....#.", ".#.....#.", "#########", "#.......#", "#...#...#", "#...#...#", "#.......#", "#########"}
)

func main() {
	white := hex(0xFFFFFF)
	ctrl := func(rows []string) *image.NRGBA { return thin(16, white, true, rows...) }

	// form buttons and slots of the game pack (accept, decline and search
	// are the menu pack's, common/ui puts them on its own buttons)
	write(packUI, "icon_exit", leave(imgio.Load(filepath.Join(packUI, "icon_enter.png"))))
	write(packUI, "icon_friend_add", bold(addUser...))
	write(packUI, "icon_invite", bold(invite...))
	write(packUI, "icon_key", bold(key...))
	write(packUI, "icon_kick", bold(kick...))
	write(packUI, "icon_mail", bold(mail...))
	write(packUI, "icon_members", bold(people...))
	write(packUI, "icon_delete", bold(bin...))
	write(packUI, "icon_blocked", bold(blocked...))
	write(packUI, "icon_locked", bold(locked...))
	write(packUI, "icon_back", bold(back...))
	write(packUI, "slot_locked", bold(locked...))
	write(packUI, "icon_fav_on", bold(star...))
	write(packUI, "icon_fav_off", bold(strings.Split(strings.ReplaceAll(strings.Join(star, ","), "Y", "M"), ",")...))
	write(packUI, "slot_empty_lock", faint(slotLock...))

	// the menu pack's lobby icons, pagers and quick bar
	write(sguiUI, "icon_accept", bold(accept...))
	write(sguiUI, "icon_decline", bold(decline...))
	write(sguiUI, "icon_search", bold(lens...))
	write(sguiUI, "icon_person", bold(person...))
	write(sguiUI, "icon_people", bold(people...))
	write(sguiUI, "icon_crown", bold(crown...))
	write(sguiUI, "icon_cube", bold(cube...))
	write(sguiUI, "icon_help", bold(help...))
	write(sguiUI, "chevron_left", ctrl(chevron))
	write(sguiUI, "chevron_right", ctrl(mirror(chevron)))
	write(sguiUI, "arrow_left", ctrl(pageLeft))
	write(sguiUI, "arrow_right", ctrl(mirror(pageLeft)))
	write(sguiUI, "arrow_up", ctrl(turn(pageLeft)))
	write(sguiUI, "arrow_down", ctrl(turn(turn(turn(pageLeft)))))
	write(sguiUI, "lobby_left", bold(lobbyBack...).SubImage(image.Rect(4, 4, 12, 12)))
	write(sguiUI, "lobby_right", bold(mirror(lobbyBack)...).SubImage(image.Rect(4, 4, 12, 12)))
	write(sguiUI, "quick_put_all", thin(12, white, false, putAll...))
	write(sguiUI, "quick_take_all", thin(12, white, false, takeAll...))
	write(sguiUI, "quick_put_matching", thin(12, white, false, putMatch...))
	write(sguiUI, "quick_take_matching", thin(12, white, false, takeMatch...))
	write(sguiUI, "quick_sort", thin(12, white, false, sort...))

	// the buttons of machine windows, the terminal and filters (items, see
	// machine.Button)
	write(packItems, "machine_info", ctrl(info))
	write(packItems, "btn_stopped", bold(blocked...))
	for name, rows := range map[string][]string{
		"page_left":     pageLeft,
		"page_right":    mirror(pageLeft),
		"search":        search,
		"sort":          sort,
		"grid":          grid,
		"tasks":         tasks,
		"book":          book,
		"take_matching": takeMatch,
		"put_all":       putAll,
		"back":          chevron,
		"up":            turn(pageLeft),
		"down":          turn(turn(turn(pageLeft))),
	} {
		write(packItems, "btn_"+name, ctrl(rows))
	}
	write(packItems, "btn_allow", thin(16, hex(0x7CE05A), true, allow...))
	write(packItems, "btn_deny", thin(16, hex(0xFF5A4E), true, deny...))
}
