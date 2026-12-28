package codex

import (
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
)

// A tile keeps the method heading and its recipes together. The original
// board pads each recipe group to eleven columns. Reclaim only outer blanks,
// retaining empty crafting grid cells and the full width of prose.
type detailTile struct {
	rows  guideRows
	width int
}

func detailBlocks(s *core.Session, lang string, cards []Card) []codexBlock {
	var tiles []detailTile
	last := ""
	for _, b := range Blocks(cards) {
		for len(b.Rows) > 0 {
			if len(tiles) == 0 || last != b.name || len(tiles[len(tiles)-1].rows)+len(b.Rows) > invui.GuideVisibleRows {
				head := codexHeadRow(s, lang, Card{Head: b.Head, name: b.name})
				tiles = append(tiles, detailTile{rows: guideRows{head}, width: 5})
				last = b.name
			}
			t := &tiles[len(tiles)-1]
			n := min(len(b.Rows), invui.GuideVisibleRows-len(t.rows))
			for _, row := range b.Rows[:n] {
				r := row[b.Offset:]
				t.width = max(t.width, cardWidth(Card{Rows: [][]ui.BoardCell{r}}))
				t.rows = append(t.rows, r)
			}
			b.Rows = b.Rows[n:]
		}
	}
	var out []codexBlock
	for len(tiles) > 0 {
		cols, n := detailColumns(tiles)
		var band codexBlock
		width := len(cols) - 1
		for _, col := range cols {
			width += col.width
		}
		gap := 1
		if len(cols) > 1 {
			gap += min(3, (invui.GridColumns-width)/(len(cols)-1))
		}
		x := (invui.GridColumns - width - (gap-1)*(len(cols)-1)) / 2
		for _, col := range cols {
			for y, row := range col.rows {
				if y == len(band.Rows) {
					band.Rows = append(band.Rows, make([]ui.BoardCell, invui.GridColumns))
				}
				copy(band.Rows[y][x:x+col.width], row)
			}
			x += col.width + gap
		}
		out = append(out, band)
		tiles = tiles[n:]
	}
	return out
}

// At most three columns fit. Prefer side-by-side methods, but stack two
// short ones if doing so saves a page. Keep source order down each column.
func detailColumns(tiles []detailTile) (best []detailTile, count int) {
	var visit func([]detailTile, int, int)
	visit = func(cols []detailTile, n, room int) {
		if n > count || (n == count && len(cols) > len(best)) {
			best = append(best[:0], cols...)
			count = n
		}
		if n == len(tiles) || tiles[n].width > room {
			return
		}
		t := tiles[n]
		visit(append(cols, t), n+1, room-t.width-1)
		if n+1 < len(tiles) {
			next := tiles[n+1]
			t.width = max(t.width, next.width)
			if t.width <= room && len(t.rows)+len(next.rows) <= invui.GuideVisibleRows {
				t.rows = append(t.rows[:len(t.rows):len(t.rows)], next.rows...)
				visit(append(cols, t), n+2, room-t.width-1)
			}
		}
	}
	visit(nil, 0, invui.GridColumns)
	return best, count
}
