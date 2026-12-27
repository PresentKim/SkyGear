package screens

import (
	"fmt"
	"slices"
	"strings"

	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/presentkim/skygear/common/hud"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
)

const researchKey = "sidebar.quest.research"

// advStep is a step of an advancement as its screens write it: where it is
// done, what it is about there (the research or the item crafted, empty for
// another step) and what to do, which is told when that is not enough (Tell).
// Needs are what it takes, with what the player has of it.
type advStep struct {
	Where, About, Text string
	Needs              []hud.QuestRow
	Done, Tell         bool
}

// advSteps are the steps of a. A hint not cut into steps in lang (English)
// follows the research and the crafting the default language's hint has. The
// needs of the steps left count inv; with inv nil there are none.
func advSteps(s *core.Session, lang string, a *advancement.Advancement, inv *inventory.Inventory) []advStep {
	all := progress.Advanced(s, a.ID)
	goal, hasGoal := progress.GoalResearch(a)
	research := func(st *advStep) {
		if !hasGoal {
			return
		}
		st.About = goal.Title(lang)
		st.Done = progress.Researched(s, goal.ID)
		if r, ok := progress.Step(s, goal); ok && !all && inv != nil {
			var q hud.Quest
			if r != goal {
				// The research to do before the goal opens.
				q.Rows = []hud.QuestRow{{Left: i18n.T(lang, "advancement.node.before") + "§f" + r.Title(lang)}}
			}
			addCost(&q, s, lang, r, inv)
			st.Needs = q.Rows
		}
	}
	craftKey, crafts := advancement.CraftStep(a)
	craft := func(st *advStep) {
		out, ok := advancement.Stack(a)
		if !ok {
			return
		}
		st.About = naming.ItemName(lang, out)
		if all || inv == nil {
			return
		}
		if cr, ok := craftRecipe(out.Item(), a.From, inv); ok {
			var q hud.Quest
			addReqs(&q, lang, cr, inv)
			st.Needs = q.Rows
		}
	}

	hints := advancement.HintSteps(lang, a)
	if !slices.ContainsFunc(hints, func(h advancement.HintStep) bool { return h.Where != "" }) {
		var first []advancement.HintStep
		for _, h := range advancement.HintSteps(i18n.Default, a) {
			if h.Where == i18n.T(i18n.Default, researchKey) {
				first = append(first, advancement.HintStep{Where: i18n.T(lang, researchKey)})
			} else if crafts && h.Where == i18n.T(i18n.Default, craftKey) {
				first = append(first, advancement.HintStep{Where: i18n.T(lang, craftKey)})
			}
		}
		hints = append(first, hints...)
	}
	var steps []advStep
	for _, h := range hints {
		st := advStep{Where: h.Where, Text: strings.Join(h.Lines, " ")}
		switch {
		case h.Where == "":
			st.Text = strings.Join(h.Lines, "\n§7")
		case h.Where == i18n.T(lang, researchKey):
			research(&st)
		case crafts && h.Where == i18n.T(lang, craftKey):
			craft(&st)
		}
		st.Done = st.Done || all
		st.Tell = st.About == "" || inv != nil && !st.Done && len(st.Needs) == 0
		steps = append(steps, st)
	}
	return steps
}

// stepLines writes steps a line each, the ones done in green, and under it
// what the step needs or what to do. Several steps are numbered.
func stepLines(steps []advStep) []string {
	var lines []string
	n, places := 0, 0
	for _, st := range steps {
		if st.Where != "" {
			places++
		}
	}
	for _, st := range steps {
		if st.Where != "" {
			n++
			head := st.Where
			if places > 1 {
				head = fmt.Sprintf("%d. %s", n, st.Where)
			}
			colour := "§e"
			if st.Done {
				colour = "§a"
			}
			if st.About != "" {
				head += " §7· §f" + st.About
			}
			lines = append(lines, colour+head)
		}
		if st.Tell && st.Text != "" {
			lines = append(lines, "§7"+st.Text)
		}
		for _, r := range st.Needs {
			lines = append(lines, strings.TrimRight("   "+r.Left+" "+r.Right, " "))
		}
	}
	return lines
}
