package codex

import (
	"fmt"
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/sgitem"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/decor"
	"github.com/presentkim/skygear/content/skygear/farm"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/naming"
)

// Modes of an item's page, like a recipe viewer's R and U.
const (
	codexSourcesMode = iota
	codexUsesMode
)

type guideRows [][]ui.BoardCell

// Keep a recipe and its heading together. Repeat the heading if a long
// list spans pages, splitting only blocks taller than an entire page.
func recipePages(s *core.Session, lang string, blocks []codexBlock) []guideRows {
	var pages []guideRows
	var rows guideRows
	last := ""
	for _, b := range blocks {
		for len(b.Rows) > 0 {
			heading := b.name != "" && (last != b.name || len(rows) == 0)
			need := len(b.Rows)
			if heading {
				need++
			}
			if len(rows) > 0 && len(rows)+need > invui.GuideRows {
				pages = append(pages, rows)
				rows = nil
				continue
			}
			if heading {
				rows = append(rows, guideRow(shiftRow(codexHeadRow(s, lang, Card{Head: b.Head, name: b.name}), b.Offset)))
			}
			last = b.name
			n := min(len(b.Rows), invui.GuideRows-len(rows))
			for _, r := range b.Rows[:n] {
				rows = append(rows, guideRow(r))
			}
			b.Rows = b.Rows[n:]
		}
	}
	return append(pages, rows)
}

func guideRow(r []ui.BoardCell) []ui.BoardCell {
	pad := max(0, (invui.GridColumns-len(r))/2)
	return append(make([]ui.BoardCell, pad), r...)
}

func showRecipes(s *core.Session, p *player.Player, tab Tab, g ui.Guide, blocks []codexBlock, page int, hint string, reopen func(*player.Player, int)) {
	lang := i18n.Of(p)
	pages := recipePages(s, lang, blocks)
	page = max(0, min(page, len(pages)-1))
	codexAt(s, p, func(p *player.Player) { reopen(p, page) })
	g.Tabs = append(codexTabs(s, p, tab), codexBack(s, p))
	g.Rows, g.Page, g.Pages = pages[page], page, len(pages)
	g.Footer = i18n.T(lang, hint)
	if len(g.Rows) == 0 {
		g.Footer = i18n.T(lang, "codex.item.nothing")
	}
	if g.Pages > 1 {
		g.Footer = fmt.Sprintf("§f%d / %d    §7%s", page+1, g.Pages, g.Footer)
	}
	g.Turn = func(p *player.Player, _ *world.Tx, n int) { reopen(p, n) }
	ui.ShowGuide(p, g)
}

func choice(label, icon string, active bool, choose func(*player.Player)) ui.Option {
	o := ui.Option{Label: label, Icon: icon}
	if active {
		o.Label = "§a" + label
	} else {
		o.Run = func(p *player.Player, _ *world.Tx) { choose(p) }
	}
	return o
}

func ShowItem(s *core.Session, p *player.Player, it item.Stack) {
	showCodexItemAt(s, p, item.NewStack(it.Item(), 1), codexSourcesMode, 0)
}

func showCodexItemAt(s *core.Session, p *player.Player, it item.Stack, mode, page int) {
	lang := i18n.Of(p)
	codexSeen(s, p, it)
	open := func(p *player.Player, n int) { showCodexItemAt(s, p, it, mode, n) }
	g := ui.Guide{Title: naming.UIItemName(lang, it)}
	for m, key := range []string{"codex.item.sources", "codex.item.uses"} {
		icon := []world.Item{block.CraftingTable{}, block.Chest{}}[m]
		g.Actions = append(g.Actions, choice(i18n.T(lang, key), formicon.Of(item.NewStack(icon, 1)), mode == m, func(p *player.Player) { showCodexItemAt(s, p, it, m, 0) }))
	}
	favIcon, favKey := "textures/ui/sg/icon_fav_off", "codex.fav.add"
	if IsFavourite(s, p, it) {
		favIcon, favKey = "textures/ui/sg/icon_fav_on", "codex.fav.remove"
	}
	g.Actions = append(g.Actions, ui.Option{Icon: favIcon, Label: i18n.T(lang, favKey), Run: func(p *player.Player, tx *world.Tx) {
		if tx.World() == s.World {
			ToggleFavourite(s, p, it)
		}
		open(p, page)
	}})
	var cards []Card
	if mode == codexUsesMode {
		cards = UseCards(s, lang, it)
	} else {
		cards = SourceCards(s, lang, it)
		if raw, ok := codexRawCard(s, p, lang, it); ok {
			cards = append(cards, raw)
		}
	}
	showRecipes(s, p, codexNoTab, g, Blocks(cards), page, "codex.guide.recipe", open)
}

// codexRawCard is what an item takes in raw materials, down the recipe
// chain: each with how many it takes on the slot and how many p holds in the
// tooltip.
func codexRawCard(s *core.Session, p *player.Player, lang string, it item.Stack) (Card, bool) {
	if _, ok := codexRecipeOf(it); !ok {
		return Card{}, false
	}
	var rows [][]ui.BoardCell
	for i, l := range Raw(it, 1) {
		if i%ui.BoardColumns == 0 {
			rows = append(rows, BlankRow())
		}
		have := core.CountPlain(p.Inventory(), l.Stack.Item())
		colour := "§c"
		if have >= max(1, l.Count) {
			colour = "§a"
		}
		rows[len(rows)-1][i%ui.BoardColumns] = codexCell(s, lang, l.Stack, countLabel(l.Count), colour+fmt.Sprintf(i18n.T(lang, "codex.card.have"), have))
	}
	return Card{name: i18n.T(lang, "codex.card.raw"), Rows: rows}, len(rows) > 0
}

func selector(lang, key string, items []item.Stack, which int, pick func(*player.Player, int)) []ui.BoardCell {
	row := make([]ui.BoardCell, invui.GridColumns)
	row[0] = ui.TextCell("§e" + i18n.T(lang, key))
	for i, st := range items {
		sl := ui.ItemSlot{Icon: formicon.Of(st), Tip: decor.TipName(lang, st), Selected: i == which}
		if i != which {
			sl.Run = func(p *player.Player, _ *world.Tx) { pick(p, i) }
		}
		row[len(row)-len(items)+i] = ui.SlotCell(sl)
	}
	return row
}

// Reflow all drops of a single input across the wider guide. Continuation
// rows leave the name column empty so each tier appears exactly once.
func namedBlock(lang string, st item.Stack, c Card, arrow int) codexBlock {
	row := make([]ui.BoardCell, invui.GridColumns)
	row[0] = c.Rows[0][0]
	row[1] = ui.TextCell(naming.UIItemName(lang, st))
	row[arrow] = ui.Arrow()
	b := codexBlock{Rows: [][]ui.BoardCell{row}}
	col := arrow + 1
	for _, r := range c.Rows {
		for _, cell := range r[2:] {
			if cell.IsBlank() {
				continue
			}
			if col == len(row) {
				row = make([]ui.BoardCell, invui.GridColumns)
				b.Rows = append(b.Rows, row)
				col = arrow + 1
			}
			row[col] = cell
			col++
		}
	}
	return b
}

func showCodexSieve(s *core.Session, p *player.Player) { showCodexSieveAt(s, p, 0, 0) }
func showCodexSieveAt(s *core.Session, p *player.Player, which, page int) {
	lang := i18n.Of(p)
	ins := SieveInputs()
	var items []item.Stack
	for _, in := range ins {
		items = append(items, item.NewStack(in, 1))
	}
	g := ui.Guide{Title: ui.SubTitle(i18n.T(lang, "codex.sieve"), naming.UIItemName(lang, items[which])),
		Selector: selector(lang, "codex.guide.block", items, which, func(p *player.Player, i int) { showCodexSieveAt(s, p, i, 0) })}
	var blocks []codexBlock
	for i, c := range SieveCards(s, lang, ins[which]) {
		blocks = append(blocks, namedBlock(lang, item.NewStack(sgitem.Mesh{Tier: sgitem.MeshTiers[i].Tier}, 1), c, 5))
	}
	showRecipes(s, p, codexSieveTab, g, blocks, page, "codex.guide.drop", func(p *player.Player, n int) { showCodexSieveAt(s, p, which, n) })
}

func showCodexProcess(s *core.Session, p *player.Player) { showCodexProcessAt(s, p, 0, 0) }
func showCodexProcessAt(s *core.Session, p *player.Player, which, page int) {
	lang := i18n.Of(p)
	procs := Processes()
	var items []item.Stack
	for _, pr := range procs {
		items = append(items, pr.Head)
	}
	g := ui.Guide{Title: ui.SubTitle(i18n.T(lang, "codex.process"), naming.UIItemName(lang, items[which])),
		Selector: selector(lang, "codex.guide.machine", items, which, func(p *player.Player, i int) { showCodexProcessAt(s, p, i, 0) })}
	cards := procs[which].Cards(s, lang)
	for i := range cards {
		cards[i].name = ""
	}
	showRecipes(s, p, codexProcessTab, g, Blocks(cards), page, "codex.guide.recipe", func(p *player.Player, n int) { showCodexProcessAt(s, p, which, n) })
}

func showCodexMobs(s *core.Session, p *player.Player) { showMobsAt(s, p, 0, 0) }
func showMobsAt(s *core.Session, p *player.Player, group, page int) {
	lang := i18n.Of(p)
	g := ui.Guide{Title: i18n.T(lang, "codex.mobs")}
	for i, key := range []string{"codex.guide.sim", "codex.guide.magic", "codex.guide.hunt"} {
		icon := []string{formicon.Of(machine.Item(machine.KindSimulator)), codexTabIcon(codexSieveTab), codexTabIcon(codexMobsTab)}[i]
		g.Actions = append(g.Actions, choice(i18n.T(lang, key), icon, i == group, func(p *player.Player) { showMobsAt(s, p, i, 0) }))
	}
	cards := mobGroup(s, lang, group)
	for i := range cards {
		cards[i].name = ""
	}
	var blocks []codexBlock
	if group == 0 {
		for i, c := range cards {
			blocks = append(blocks, namedBlock(lang, item.NewStack(sgitem.Essence{Mob: sgitem.MobKinds[i]}, 1), c, 8))
		}
	} else {
		blocks = Blocks(cards)
	}
	hint := []string{"codex.guide.simHint", "codex.guide.magicHint", "codex.guide.huntHint"}[group]
	showRecipes(s, p, codexMobsTab, g, blocks, page, hint, func(p *player.Player, n int) { showMobsAt(s, p, group, n) })
}

func showCodexPlants(s *core.Session, p *player.Player) { showPlantsAt(s, p, 0) }
func showPlantsAt(s *core.Session, p *player.Player, page int) {
	lang := i18n.Of(p)
	var blocks []codexBlock
	for _, pk := range farm.PlantKinds {
		blocks = append(blocks, namedBlock(lang, item.NewStack(farm.PlantSeed{Seed: pk.Seed}, 1), plantCard(s, lang, pk), 7))
	}
	header := make([]ui.BoardCell, invui.GridColumns)
	header[0] = ui.TextCell("§e" + i18n.T(lang, "codex.guide.seed"))
	header[8] = ui.TextCell("§e" + i18n.T(lang, "codex.guide.yield"))
	g := ui.Guide{Title: i18n.T(lang, "codex.plants"), Selector: header}
	showRecipes(s, p, codexPlantsTab, g, blocks, page, "codex.guide.plantHint", func(p *player.Player, n int) { showPlantsAt(s, p, n) })
}
