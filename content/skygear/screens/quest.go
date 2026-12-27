package screens

import (
	"fmt"
	"strings"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/item/recipe"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/hud"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/codex"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/dimension"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/tinker"
)

// Widths of the quest panel's texts in GUI units (scoreboards.json sg_quest):
// a title beside the icon, a row, and a row after its item icon.
const (
	titleWidth = 106
	rowWidth   = 124
	nameWidth  = 112
)

// maxHintRows is the most rows the lines of a hint take: a hint without
// steps (English) is long, and the sidebar has 15 rows in all.
const maxHintRows = 8

// QuestPanel is the quest panel: the next advancement and what to do for it
// now. While a research is to be done first that is the research and what it
// costs, then what crafting its item takes, else the steps of the hint and how far a counted advancement is. Once
// every advancement is done it is the next research. The rows count what inv
// holds of each item (nothing when inv is nil).
func QuestPanel(s *core.Session, lang string, inv *inventory.Inventory) hud.Quest {
	a, ok := progress.NextAdvancement(s)
	if !ok {
		r, ok := nextResearch(s)
		if !ok {
			return titled(hud.Quest{}, i18n.T(lang, "sidebar.quest.advancement"), i18n.T(lang, "sidebar.quest.allResearch"))
		}
		var q hud.Quest
		if it, ok := researchItem(r); ok {
			q.Icon = it
		}
		addCost(&q, s, lang, r, inv)
		return titled(q, i18n.T(lang, "sidebar.quest.nextResearch"), r.Title(lang))
	}
	var q hud.Quest
	if st, ok := advancement.Stack(a); ok {
		q.Icon = st.Item()
	}
	if r, ok := researchStep(s, a); ok {
		q.Rows = append(q.Rows, headRows(i18n.T(lang, "sidebar.quest.research"), r.Title(lang))...)
		addCost(&q, s, lang, r, inv)
	} else if !addCraft(&q, lang, a, inv) {
		q.Rows = hintRows(lang, a)
		addCount(&q, s, lang, a, inv)
	}
	return titled(q, i18n.T(lang, "sidebar.quest.advancement"), a.Title(lang))
}

// titled gives q its title under the small line kicker. A title too long for
// one line takes both.
func titled(q hud.Quest, kicker, title string) hud.Quest {
	q.Kicker, q.Title = "§e"+kicker, "§f"+title
	if lines := wrapText(title, titleWidth); len(lines) > 1 {
		q.Kicker, q.Title = "§f"+lines[0], "§f"+cutText(strings.Join(lines[1:], " "), titleWidth)
	}
	return q
}

// researchStep is the research to do now for a, if it waits on one.
func researchStep(s *core.Session, a *advancement.Advancement) (*progress.Research, bool) {
	g, ok := progress.GoalResearch(a)
	if !ok {
		return nil, false
	}
	return progress.Step(s, g)
}

// headRows are the row of where a step is done, with what it is about at the
// right, or on a row of its own when both do not fit in one.
func headRows(where, about string) []hud.QuestRow {
	if textUnits(where)+textUnits(about)+8 <= rowWidth {
		return []hud.QuestRow{{Left: "§f" + where, Right: "§e" + about}}
	}
	return []hud.QuestRow{{Left: "§f" + where}, {Left: "§e" + cutText(about, rowWidth)}}
}

// hintRows are the steps of a's hint left to do once no research is: all but
// the ones at the research table, unless the hint has only those (any research
// that costs an essence).
func hintRows(lang string, a *advancement.Advancement) []hud.QuestRow {
	steps := advancement.HintSteps(lang, a)
	var left []advancement.HintStep
	for _, st := range steps {
		if st.Where != i18n.T(lang, "sidebar.quest.research") {
			left = append(left, st)
		}
	}
	if len(left) == 0 {
		left = steps
	}
	var rows []hud.QuestRow
	for _, st := range left {
		if st.Where != "" {
			rows = append(rows, hud.QuestRow{Left: "§e" + st.Where})
		}
		lines := st.Lines
		for _, l := range lines {
			if textUnits(l) > rowWidth {
				lines = wrapText(strings.Join(st.Lines, " "), rowWidth)
				break
			}
		}
		for _, l := range lines {
			rows = append(rows, hud.QuestRow{Left: "§f" + l})
		}
	}
	return rows[:min(len(rows), maxHintRows)]
}

// addCost adds what a research spends to q, one row per item, and fills the
// bar by how much of it all inv holds.
func addCost(q *hud.Quest, s *core.Session, lang string, r *progress.Research, inv *inventory.Inventory) {
	have, need := 0, 0
	for _, c := range r.Cost {
		n := progress.Need(s, r, c)
		h := 0
		if inv != nil {
			h = min(core.CountPlain(inv, c.Item), n)
		}
		q.Rows = append(q.Rows, countRow(c.Item, naming.ItemName(lang, item.NewStack(c.Item, 1)), h, n))
		have, need = have+h, need+n
	}
	setProgress(q, have, need)
}

// addCraft makes q's rows the item a is crafted for and what its recipe takes,
// if a is done by crafting.
func addCraft(q *hud.Quest, lang string, a *advancement.Advancement, inv *inventory.Inventory) bool {
	step, ok := advancement.CraftStep(a)
	if !ok {
		return false
	}
	out, ok := advancement.Stack(a)
	if !ok {
		return false
	}
	cr, ok := craftRecipe(out.Item(), a.From, inv)
	if !ok {
		return false
	}
	q.Rows = headRows(i18n.T(lang, step), naming.ItemName(lang, out))
	addReqs(q, lang, cr, inv)
	return true
}

// addReqs adds what the recipe cr takes to q, one row per ingredient, and
// fills the bar by how much of it all inv holds.
func addReqs(q *hud.Quest, lang string, cr *machinerecipe.Crafter, inv *inventory.Inventory) {
	have, need := 0, 0
	for _, req := range cr.Reqs {
		st := reqStack(req)
		h := min(countReq(inv, req), req.Count)
		q.Rows = append(q.Rows, countRow(st.Item(), naming.ItemName(lang, st), h, req.Count))
		have, need = have+h, need+req.Count
	}
	setProgress(q, have, need)
}

// craftRecipe is the recipe to show for making it: one inv holds everything
// for, else the first with the ingredient from, else the first.
func craftRecipe(it world.Item, from string, inv *inventory.Inventory) (*machinerecipe.Crafter, bool) {
	name, _ := it.EncodeItem()
	var first *machinerecipe.Crafter
	fits := false
	for _, cr := range machinerecipe.Crafters() {
		// By name: a recipe's result may be another variant of the item.
		if out, _ := cr.Out.Item().EncodeItem(); out != name {
			continue
		}
		ready, has := true, false
		for _, req := range cr.Reqs {
			ready = ready && countReq(inv, req) >= req.Count
			n, _ := reqStack(req).Item().EncodeItem()
			has = has || from != "" && n == naming.UnlockName(from)
		}
		if ready {
			return cr, true
		}
		if first == nil || has && !fits {
			first, fits = cr, has
		}
	}
	return first, first != nil
}

// reqStack is the item an ingredient is shown by.
func reqStack(req machinerecipe.CrafterReq) item.Stack {
	if tag, ok := req.Need.(recipe.ItemTag); ok {
		if st := codex.TagStack(tag); !st.Empty() {
			return st
		}
	}
	if st, ok := req.Need.(item.Stack); ok {
		return item.NewStack(st.Item(), 1)
	}
	return item.NewStack(item.Paper{}, 1)
}

// countReq counts the items in inv that are the ingredient.
func countReq(inv *inventory.Inventory, req machinerecipe.CrafterReq) int {
	n := 0
	if inv != nil {
		for _, st := range inv.Slots() {
			if machinerecipe.MatchReq(st, req) {
				n += st.Count()
			}
		}
	}
	return n
}

// addCount adds how far a counted advancement is to q: the island's stars in
// the second dimension, its chunks, or the highest level of a tinkered tool in
// inv.
func addCount(q *hud.Quest, s *core.Session, lang string, a *advancement.Advancement, inv *inventory.Inventory) {
	key, have, need := "", 0, 0
	for _, g := range dimension.StarGoals {
		if g.ID == a.ID {
			key, have, need = "sidebar.quest.stars", dimension.TotalStars(s), g.Stars
		}
	}
	for _, g := range island.ChunkGoals {
		if g.ID == a.ID {
			key, have, need = "sidebar.quest.chunks", len(island.StateOf(s).Chunks), g.Chunks
		}
	}
	if a.ID == advancement.Tool5 && inv != nil {
		key, need = "sidebar.quest.toolLevel", tinker.Tool5Level
		for _, st := range inv.Items() {
			if _, ok := st.Item().(tinker.Tool); ok {
				have = max(have, tinker.ToolLevel(tinker.ToolXP(st)))
			}
		}
	}
	if key == "" {
		return
	}
	q.Rows = append(q.Rows, countRow(q.Icon, i18n.T(lang, key), have, need))
	setProgress(q, have, need)
}

// countRow is a row of how many of something there are out of the number
// needed: green once there are enough.
func countRow(icon world.Item, name string, have, need int) hud.QuestRow {
	colour := "§e"
	if have >= need {
		colour = "§a"
	}
	count := fmt.Sprintf("%d/%d", have, need)
	return hud.QuestRow{
		Icon:  icon,
		Left:  "§f" + cutText(name, nameWidth-textUnits(count)-4),
		Right: fmt.Sprintf("%s%d§7/%d", colour, have, need),
	}
}

func setProgress(q *hud.Quest, have, need int) {
	if need > 0 {
		q.HasProgress, q.Progress = true, float64(have)/float64(need)
	}
}

// textUnits is about how wide the client draws s (no colour codes) in GUI
// units: a Hangul syllable takes 7, a Latin letter 6 and a narrow one less.
func textUnits(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case r >= 0x1100:
			n += 7
		case strings.ContainsRune("il.,:;!'|", r):
			n += 3
		case strings.ContainsRune(" tI[]", r):
			n += 4
		default:
			n += 6
		}
	}
	return n
}

// wrapText breaks s at spaces into lines of at most width units; a longer
// word stays whole.
func wrapText(s string, width int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && textUnits(cur+" "+w) > width {
			lines = append(lines, cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += w
	}
	return append(lines, cur)
}

// cutText shortens s to width units, ending it with "..." when it was longer.
func cutText(s string, width int) string {
	if textUnits(s) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && textUnits(string(r)+"...") > width {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ") + "..."
}
