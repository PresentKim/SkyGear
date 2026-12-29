package ui

import (
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/invui"
)

// Guide places either three actions or a selector above a scrolling grid.
// The footer stays at the same position on short and full pages.
type Guide struct {
	Title, Footer string
	Scroll        int // Client scroll view to keep while other views are shown.
	Tabs, Actions []Option
	Selector      []BoardCell
	Rows          [][]BoardCell
	Spaced        bool // Separate recipe rows without breaking up crafting grids.
	Page, Pages   int
	Turn          func(*player.Player, *world.Tx, int)
}

type guideData struct {
	chrome             dChrome
	scroll             int
	actions            []dButton
	selector           []dCell
	rows               [][]dCell
	spaced             bool
	footer, prev, next string
}

func ShowGuide(p *player.Player, g Guide) {
	l := newOreLayout()
	chrome, _ := l.chromeOf(g.Title, g.Tabs)
	d := guideData{scroll: g.Scroll, spaced: g.Spaced, chrome: chrome, actions: l.buttonsOf(g.Actions), footer: g.Footer}
	if len(g.Selector) > 0 {
		d.selector = l.cellsAcross(g.Selector, invui.GridColumns)
	}
	for _, r := range g.Rows {
		d.rows = append(d.rows, l.cellsAcross(r, invui.GridColumns))
	}
	if g.Pages > 1 && g.Turn != nil {
		f := FooterPager(g.Footer, g.Page, g.Pages, g.Turn).footer
		d.prev, d.next = l.id(f.prev), l.id(f.next)
	}
	showScreen(p, l, "guide", d)
}

func guidePage(d guideData) *menuPage {
	pg := newMenuPage(invui.KeyGuide)
	pg.chrome(d.chrome)
	pg.text(invui.SlotGame, invui.GuideScrollKey(d.scroll))
	if d.spaced {
		pg.text(invui.SlotBody, invui.KindBlank)
	}
	if len(d.actions) > 0 || len(d.selector) > 0 {
		pg.text(invui.SlotLogo, invui.KindBlank)
	}
	if d.footer != "" {
		pg.text(invui.SlotInfo, "§r"+d.footer)
	}
	if d.prev != "" || d.next != "" {
		pg.pageArrows(d.prev, d.next)
	}
	pg.buttons(0, invui.KindRow, d.actions)
	b := newBoard(pg, invui.GridColumns)
	for _, row := range d.rows {
		b.cells(row)
	}
	if len(d.selector) > 0 {
		b.at(invui.GuideRows, 0)
		b.cells(d.selector)
	}
	return pg
}
