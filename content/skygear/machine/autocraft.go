package machine

import (
	"fmt"
	"sort"
	"strings"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/decor"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/wintext"
)

// The auto crafter: it makes one
// crafting-table recipe over and over from the items in its 3×3 store.
// The recipe is chosen with a sample item put on its recipe slot, or from a
// list of the recipes researched; only researched recipes can be chosen.

// CrafterRecipeSlot is the window slot of the recipe (ui/sg_machine.json).
const CrafterRecipeSlot = 4

// crafterStore is how many slots the 3×3 store has.
const crafterStore = 9

type craftCheck struct {
	recipe       *machinerecipe.Crafter
	version      uint64
	valid, ready bool
	plan         [][2]int
}

// crafterPlan finds the stacks of the store that make one run of the recipe:
// the slot and how many of it to take. ok is false when something is
// missing.
func (st *State) CrafterPlan(cr *machinerecipe.Crafter) (plan [][2]int, ok bool) {
	var left [crafterStore]int
	var stacks [crafterStore]item.Stack
	for i, slot := range st.Def.Input {
		it, _ := st.Inv().Item(slot)
		if !it.Empty() {
			left[i], stacks[i] = it.Count(), it
		}
	}
	for _, req := range cr.Reqs {
		need := req.Count
		for i, slot := range st.Def.Input {
			if need == 0 {
				break
			}
			if left[i] == 0 || !machinerecipe.MatchReq(stacks[i], req) {
				continue
			}
			n := min(need, left[i])
			left[i] -= n
			need -= n
			plan = append(plan, [2]int{slot, n})
		}
		if need > 0 {
			return nil, false
		}
	}
	return plan, true
}

// setRecipe makes the crafter work on a recipe.
func (st *State) SetRecipe(cr *machinerecipe.Crafter) {
	st.Recipe, st.RecipeID = cr, cr.ID
	st.Progress = 0
	st.shownRecipe = "\x00"
}

// clearRecipe takes the recipe off.
func (st *State) clearRecipe() {
	st.Recipe, st.RecipeID = nil, ""
	st.Progress = 0
	st.shownRecipe = "\x00"
}

// showRecipe puts the recipe (or the hint) on the recipe slot when it changed.
func (st *State) showRecipe() {
	if st.shownRecipe == st.RecipeID && st.shownRecipe != "\x00" {
		return
	}
	st.shownRecipe = st.RecipeID
	it := wintext.With(item.NewStack(item.Paper{}, 1), wintext.Text{wintext.Raw("§r§7"), wintext.Key("crafter.none")}, wintext.Text{wintext.Raw("§f"), wintext.Key("crafter.none.hint")})
	if st.Recipe != nil {
		it = st.Recipe.Preview()
	}
	_ = st.Inv().SetItem(CrafterRecipeSlot, it)
}

// CrafterCandidates are the researched recipes that make an item, the
// preferred first.
func CrafterCandidates(s *core.Session, sample item.Stack) []*machinerecipe.Crafter {
	var out []*machinerecipe.Crafter
	k := naming.ItemKey(sample.Item())
	open := crafterOpener(s)
	for _, cr := range machinerecipe.Crafters() {
		if cr.OutKey == k && open(cr) {
			out = append(out, cr)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Recipe.Priority() < out[j].Recipe.Priority() })
	return out
}

// CrafterOpen reports whether a recipe is researched (or all are open).
func CrafterOpen(s *core.Session, cr *machinerecipe.Crafter) bool {
	return crafterOpener(s)(cr)
}

// crafterOpener returns crafterOpen for the researches done now.
func crafterOpener(s *core.Session) func(*machinerecipe.Crafter) bool {
	if progress.LocalOf(s).RecipesFree {
		return func(*machinerecipe.Crafter) bool { return true }
	}
	filter := progress.RecipeFilter(s)
	return func(cr *machinerecipe.Crafter) bool { return filter(cr.Recipe) }
}

// runCrafter makes the recipe: the ingredients are used when the interval
// has passed and the result fits the output.
func runCrafter(s *core.Session, st *State) {
	if st.Recipe == nil && st.RecipeID != "" {
		st.Recipe = machinerecipe.CrafterByID(st.RecipeID)
	}
	if st.dropRecipe {
		st.dropRecipe = false
		st.clearRecipe()
	}
	if sample := st.Sample; !sample.Empty() {
		st.Sample = item.Stack{}
		if c := CrafterCandidates(s, sample); len(c) > 0 {
			st.SetRecipe(c[0])
		}
	}
	st.showRecipe()
	cr := st.Recipe
	if cr == nil {
		st.waiting = "machine.wait.recipe"
		st.Progress = 0
		return
	}
	// Reuse ingredient and output checks between inventory changes.
	// Always validate again on the tick that actually consumes items.
	if st.craftCheck == nil {
		st.craftCheck = &craftCheck{}
	}
	check := st.craftCheck
	if check.recipe != cr || check.version != st.invVer || st.Progress >= st.Def.Interval && check.ready {
		plan, ok := st.CrafterPlan(cr)
		*check = craftCheck{recipe: cr, version: st.invVer, plan: plan, valid: ok, ready: ok && Fits(st.Inv(), st.Def.Output, []item.Stack{cr.Out})}
	}
	if !check.valid {
		st.waiting = "monitor.reason.starved"
		st.Progress = 0
		return
	}
	if !check.ready {
		st.Stuck = StuckOutput
		return
	}
	if st.Progress < st.Def.Interval {
		st.TickWork()
		return
	}
	for _, p := range check.plan {
		it, _ := st.Inv().Item(p[0])
		_ = st.Inv().SetItem(p[0], it.Grow(-p[1]))
	}
	st.Emit(cr.Out)
	st.Progress = 0
}

// crafterStatus says what the crafter does: its recipe and what it lacks,
// and its energy.
func crafterStatus(lang string, st *State) string {
	line := i18n.T(lang, "crafter.status.none")
	if st.Recipe != nil {
		line = "§f" + naming.ItemName(lang, st.Recipe.Out) + " · "
		if _, ok := st.CrafterPlan(st.Recipe); ok {
			line += i18n.T(lang, "crafter.status.working")
		} else {
			line += fmt.Sprintf(i18n.T(lang, "crafter.status.missing"), CrafterMissing(lang, st))
		}
	}
	return strings.Join(append([]string{line}, ConsumerLines(lang, st)...), "\n")
}

// crafterPage is how many recipes a page of the recipe list shows.
const crafterPage = 96

// showCrafter shows p the researched recipes the crafter can make, the page
// page of them. Picking one sets it and opens the crafter's window again.
func showCrafter(s *core.Session, p *player.Player, pos cube.Pos, st *State, page int) {
	lang := i18n.Of(p)
	var all []*machinerecipe.Crafter
	open := crafterOpener(s)
	for _, cr := range machinerecipe.Crafters() {
		if open(cr) {
			all = append(all, cr)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return naming.ItemName(lang, all[i].Out) < naming.ItemName(lang, all[j].Out) })
	pages := max(1, (len(all)+crafterPage-1)/crafterPage)
	page = min(max(page, 0), pages-1)
	all = all[page*crafterPage : min(len(all), (page+1)*crafterPage)]
	recipes := make([]ui.ItemSlot, len(all))
	for i, cr := range all {
		sl := ui.ItemSlot{Icon: formicon.Of(cr.Out), Tip: decor.TipName(lang, cr.Out) + "\n" + strings.Join(cr.Tip(lang), "\n"), Selected: st.Recipe == cr}
		if cr.Out.Count() > 1 {
			sl.Count = fmt.Sprint(cr.Out.Count())
		}
		sl.Run = func(p *player.Player, tx *world.Tx) {
			if m, ok := tx.Block(pos).(Machine); ok && m.State == st {
				st.SetRecipe(cr)
				st.OpenFromMenu(p)
			}
		}
		recipes[i] = sl
	}
	opts := ui.BarPager(p, page, pages, func(p *player.Player, _ *world.Tx, page int) { showCrafter(s, p, pos, st, page) })
	opts = append(opts, ui.Back(i18n.T(lang, "ui.input.back"), func(p *player.Player, _ *world.Tx) { st.OpenFromMenu(p) }))
	ui.ItemGrid(p, i18n.T(lang, "machine.crafter.name"), crafterStatus(lang, st), recipes, opts...)
}
