package codex

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/creative"
	"github.com/df-mc/dragonfly/server/item/recipe"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/textsearch"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/decor"
	"github.com/presentkim/skygear/content/skygear/farm"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/sgitem"
	"github.com/presentkim/skygear/content/skygear/sievetable"
	"github.com/presentkim/skygear/content/skygear/textfmt"
	"github.com/presentkim/skygear/content/skygear/tinker"
)

// The codex as a recipe viewer: an index of every
// item it can say something about, a search over the index, and links from an
// item to the items it is made from and the items it is made into, so that a
// player follows a chain of production by pressing items.

// codexEntry is one item of the index.
type codexEntry struct {
	Stack item.Stack
	name  string
}

var (
	codexIndexOnce   sync.Once
	codexIndexStacks []item.Stack
	codexIndexByKey  = map[string]item.Stack{}
	codexIndexMu     sync.Mutex
	codexIndexByLang = map[string][]codexEntry{}
)

// Index lists the items the codex knows something about (a source or a
// use) that play a part in Sky Gear (codexRelevant), by their name in
// lang. The items are found once, from the creative inventory: every item
// and block of the game is registered there, and so are the vanilla ones the
// game's tables use; each language's list is sorted once.
func Index(lang string) []codexEntry {
	codexIndexOnce.Do(func() {
		var s *core.Session // the lookups read static tables, not session state
		relevant := Relevant()
		seen := map[string]bool{}
		for _, c := range creative.Items() {
			st := c.Stack
			if st.Empty() {
				continue
			}
			k := naming.ItemKey(st.Item())
			if seen[k] || !relevant[k] {
				continue
			}
			seen[k] = true
			st = st.Grow(1 - st.Count())
			if len(Sources(s, i18n.Default, st)) == 0 && len(Uses(s, i18n.Default, st)) == 0 &&
				len(codexWorkFor(s, i18n.Default, st, true)) == 0 && len(codexWorkFor(s, i18n.Default, st, false)) == 0 {
				continue
			}
			codexIndexStacks = append(codexIndexStacks, st)
			codexIndexByKey[k] = st
		}
	})
	codexIndexMu.Lock()
	defer codexIndexMu.Unlock()
	if list, ok := codexIndexByLang[lang]; ok {
		return list
	}
	list := make([]codexEntry, len(codexIndexStacks))
	for i, st := range codexIndexStacks {
		list[i] = codexEntry{Stack: st, name: naming.ItemName(lang, st)}
	}
	slices.SortStableFunc(list, func(a, b codexEntry) int {
		return strings.Compare(textfmt.PlainName(a.name), textfmt.PlainName(b.name))
	})
	codexIndexByLang[lang] = list
	return list
}

// Relevant are the items (naming.ItemKey) a player meets in Dragon
// Factory: the game's own items, what its tables take and give, the results
// of the recipes research opens, and everything those are made of down to
// the raw materials. Vanilla items the game never asks for are left out.
func Relevant() map[string]bool {
	open := map[string]bool{}
	for _, n := range progress.BaseUnlocks {
		open[naming.UnlockName(n)] = true
	}
	for i := range progress.Tree {
		for _, n := range progress.Tree[i].Unlocks {
			open[naming.UnlockName(n)] = true
		}
	}
	rel := map[string]bool{}
	var queue []item.Stack
	add := func(w world.Item) {
		if w == nil {
			return
		}
		if k := naming.ItemKey(w); !rel[k] {
			rel[k] = true
			queue = append(queue, item.NewStack(w, 1))
		}
	}
	pick := func(it world.Item) {
		name, _ := it.EncodeItem()
		if strings.HasPrefix(name, "skygear:") || open[progress.RecipeKey(it)] {
			add(it)
		}
	}
	for _, it := range world.Items() {
		pick(it)
	}
	for _, c := range creative.Items() {
		if !c.Stack.Empty() {
			pick(c.Stack.Item())
		}
	}
	for i := range progress.Tree {
		for _, c := range progress.Tree[i].Cost {
			add(c.Item)
		}
	}
	for _, in := range SieveInputs() {
		add(in)
		for _, t := range sgitem.MeshTiers {
			for _, d := range sievetable.Tables[t.Tier][naming.ItemKey(in)] {
				add(d.Item.Item())
			}
		}
		for _, mob := range sgitem.MobKinds {
			for _, d := range sievetable.MagicThemes[mob].Adds[naming.ItemKey(in)] {
				add(d.Item.Item())
			}
		}
	}
	for _, in := range CrushInputs() {
		add(in)
	}
	for _, m := range farm.BarrelMixes() {
		add(m.In)
		add(m.Out)
	}
	for _, r := range machinerecipe.Alloys {
		add(r.A)
		add(r.B)
		add(r.Out)
	}
	for i := range machinerecipe.Labs {
		for _, in := range machinerecipe.Labs[i].In {
			add(in.Item)
		}
	}
	for _, mob := range sgitem.MobKinds {
		for _, d := range sgitem.SimDrops[mob] {
			add(d.Item)
		}
	}
	for _, pk := range farm.PlantKinds {
		for _, y := range pk.Yield {
			add(y.Item)
		}
	}
	for _, h := range tinker.HeadMaterials {
		add(h.Item)
	}
	for _, h := range tinker.HandleMaterials {
		add(h.Item)
	}
	for _, m := range tinker.ToolModifiers {
		add(m.Item)
	}
	// down to the raw materials, and through the furnace
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		if open[progress.RecipeKey(st.Item())] {
			k := naming.ItemKey(st.Item())
			for _, cr := range machinerecipe.Crafters() {
				if cr.OutKey != k {
					continue
				}
				for _, req := range cr.Reqs {
					switch need := req.Need.(type) {
					case item.Stack:
						add(need.Item())
					case recipe.ItemTag:
						if t := TagStack(need); !t.Empty() {
							add(t.Item())
						}
					}
				}
			}
		}
		// many things smelt into one (every log into charcoal): one of them
		// is enough, the one the game has, else the plainest
		if in, ok := codexOneOf(codexSmeltInputs(st), rel); ok {
			add(in.Item())
		}
		if out, ok := machine.SmeltOf(st); ok {
			add(out.Item())
		}
		if out, ok := machine.CrusherOutput(st); ok {
			add(out.Item())
		}
	}
	return rel
}

// codexOneOf picks the one of alternatives (things that each make the same
// item) a player has: none when one of them is already relevant (it is
// reachable that way), else the oak one or the one without a variant in its
// name (no deepslate, colour or other wood), as tagStack picks.
func codexOneOf(alts []item.Stack, rel map[string]bool) (item.Stack, bool) {
	if len(alts) == 0 {
		return item.Stack{}, false
	}
	for _, a := range alts {
		if rel[naming.ItemKey(a.Item())] {
			return item.Stack{}, false
		}
	}
	best, score := alts[0], -1
	for _, a := range alts {
		name, _ := a.Item().EncodeItem()
		name = strings.TrimPrefix(name, "minecraft:")
		sc := 0
		switch {
		case strings.HasPrefix(name, "oak_"):
			sc = 3
		case !strings.Contains(name, "_"):
			sc = 2
		case !strings.Contains(name, "deepslate") && !strings.Contains(name, "stripped"):
			sc = 1
		}
		if sc > score {
			best, score = a, sc
		}
	}
	return best, true
}

// Find returns the entries whose name matches query.
func Find(lang, query string) []codexEntry {
	var out []codexEntry
	for _, e := range Index(lang) {
		if textsearch.Match(query, e.name) {
			out = append(out, e)
		}
	}
	return out
}

const indexSize = invui.GridColumns * invui.GuideRows

func indexRange(n, page int) (first, end, pages int) {
	pages = max(1, (n+indexSize-1)/indexSize)
	first = max(0, min(page, pages-1)) * indexSize
	return first, min(first+indexSize, n), pages
}

func showCodexSearch(s *core.Session, p *player.Player, q string) {
	showIndex(s, p, strings.TrimSpace(q), 0, 0)
}

func showIndex(s *core.Session, p *player.Player, q string, filter, page int) {
	lang := i18n.Of(p)
	favs, recent := Favourites(s, p), codexRecent.Of(s)[p.H()]
	title := i18n.T(lang, "codex.title")
	var found []codexEntry
	if filter == 0 {
		if q == "" {
			found = Index(lang)
		} else {
			found = Find(lang, q)
			title = ui.SubTitle(title, fmt.Sprintf("%.18s", q))
		}
	} else {
		entries, key := favs, "codex.search.favourites"
		if filter == 2 {
			entries, key = recent, "codex.search.recent"
		}
		title = ui.SubTitle(title, i18n.T(lang, key))
		for _, st := range entries {
			found = append(found, codexEntry{Stack: st})
		}
	}
	first, end, pages := indexRange(len(found), page)
	page = first / indexSize
	turn := func(p *player.Player, _ *world.Tx, n int) { showIndex(s, p, q, filter, n) }
	codexAt(s, p, func(p *player.Player) { turn(p, nil, page) })
	search := ui.Option{Label: i18n.T(lang, "codex.guide.search"), Icon: "textures/ui/sg/icon_search", Run: func(p *player.Player, _ *world.Tx) {
		ui.Input(p, i18n.T(lang, "codex.title"), i18n.T(lang, "codex.search.label"), q, func(p *player.Player, _ *world.Tx, v string) { showCodexSearch(s, p, v) }, func(p *player.Player, _ *world.Tx) { turn(p, nil, page) })
	}}
	pick := func(n int, key, icon string, count int) ui.Option {
		label := fmt.Sprintf("%s §e%d", i18n.T(lang, key), count)
		if n == filter || (q != "" && n == 2 && filter == 0) {
			n = 0
			label = i18n.T(lang, "codex.search.list")
			icon = codexTabIcon(codexSearchTab)
		}
		return ui.Option{Label: label, Icon: icon, Run: func(p *player.Player, _ *world.Tx) { showIndex(s, p, "", n, 0) }}
	}
	actions := []ui.Option{search, pick(1, "codex.search.favourites", "textures/ui/sg/icon_fav_on", len(favs)), pick(2, "codex.guide.recent", "textures/ui/sg/menu_stats", len(recent))}
	stars := map[string]bool{}
	for _, st := range favs {
		stars[naming.ItemKey(st.Item())] = true
	}
	var rows [][]ui.BoardCell
	for i, e := range found[first:end] {
		if i%invui.GridColumns == 0 {
			rows = append(rows, nil)
		}
		star := ""
		if stars[naming.ItemKey(e.Stack.Item())] {
			star = "§e★ §r"
		}
		cell := ui.SlotCell(ui.ItemSlot{Icon: formicon.Of(e.Stack), Tip: star + decor.TipName(lang, e.Stack) + "\n§7" + i18n.T(lang, "codex.search.tip"),
			Run: func(p *player.Player, _ *world.Tx) { codexGo(s, p, func(p *player.Player) { ShowItem(s, p, e.Stack) }) }})
		rows[len(rows)-1] = append(rows[len(rows)-1], cell)
	}
	footer := fmt.Sprintf("§f%d / %d   §8|   §7%d – %d  /  §f%d", page+1, pages, first+1, end, len(found))
	if pages == 1 {
		footer = fmt.Sprintf(i18n.T(lang, "codex.search.all"), len(found))
	}
	if len(found) == 0 {
		footer = i18n.T(lang, []string{"codex.search.none", "codex.guide.noFav", "codex.guide.noRecent"}[filter])
	}
	ui.ShowGuide(p, ui.Guide{Title: title, Tabs: append(codexTabs(s, p, codexSearchTab), codexBack(s, p)), Actions: actions, Rows: rows, Footer: footer, Page: page, Pages: pages, Turn: turn})
}

// codexLink is an item linked from a page with how many of it the recipe
// uses or makes (0 when it is not a recipe: the item a machine turns it into).
type codexLink struct {
	Stack item.Stack
	Count int
}
