package machine

import (
	"fmt"
	"math"
	"slices"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/wintext"
)

// Recipe controls and ingredient samples are display-only slots. The input,
// output and power slots keep their saved indices and automation rules.
var labRecipes = [...]int{3, 4, 5, 12, 14}

const (
	labFill     = 21
	labStop     = 22
	labSample   = 27
	labSize     = 36
	labSelected = "§g§d§r"
)

func showLab(s *core.Session, p *player.Player, tx *world.Tx, pos cube.Pos, st *State) {
	st.drawLab(s)
	ShowMachine(s, p, tx, pos, st)
}

func (st *State) labDisplaySlot(slot int, it item.Stack) {
	old, _ := st.Inv().Item(slot)
	if !old.Equal(it) {
		_ = st.Inv().SetItem(slot, it)
	}
}

func (st *State) drawLab(s *core.Session) {
	open := LabOpenRecipes(s)
	for i, slot := range labRecipes {
		r := &machinerecipe.Labs[i]
		if !slices.Contains(open, r) {
			st.labDisplaySlot(slot, wintext.With(item.NewStack(Button{Icon: "deny"}, 1), wintext.Text{wintext.Key("lab.locked")}))
			continue
		}
		out := item.NewStack(r.Out, r.OutCount)
		name := wintext.Text{wintext.Raw("§r"), wintext.Item(out)}
		if st.Lab == r {
			name = append(name, wintext.Raw(labSelected))
		}
		lore := []wintext.Text{{wintext.Key("lab.makes", r.OutCount, r.Ticks/20)}}
		for _, in := range r.In {
			lore = append(lore, wintext.Text{wintext.Raw("§7"), wintext.Item(item.NewStack(in.Item, 1)), wintext.Raw(fmt.Sprintf(" ×%d", in.Count))})
		}
		lore = append(lore, wintext.Text{wintext.Key("lab.start")})
		st.labDisplaySlot(slot, wintext.With(out, name, lore...))
	}
	st.labDisplaySlot(labFill, wintext.With(item.NewStack(Button{Icon: "put_all"}, 1), wintext.Text{wintext.Key("lab.deposit")}))
	st.labDisplaySlot(labStop, wintext.With(item.NewStack(Button{Icon: "stopped"}, 1), wintext.Text{wintext.Key("lab.stop")}))
	st.drawLabNeeds()
}

// Samples show one batch, with a red or green underline based on the
// actual ingredients in the machine. Never rewrite the physical inputs.
func (st *State) drawLabNeeds() {
	st.labShown = st.invVer
	have := st.LabHave()
	for i := range 7 {
		sample := Filler()
		if st.Lab != nil && i < len(st.Lab.In) {
			in := st.Lab.In[i]
			it := item.NewStack(in.Item, in.Count)
			n := have[naming.ItemKey(in.Item)]
			mark := "§c"
			if n >= in.Count {
				mark = "§a"
			}
			sample = wintext.With(it, wintext.Text{wintext.Raw("§r" + mark), wintext.Item(it)}, wintext.Text{wintext.Key("lab.need", in.Count)}, wintext.Text{wintext.Key("lab.held", n)})
		}
		st.labDisplaySlot(labSample+i, sample)
	}
}

// Only take gestures on recipe buttons act. A rejected move is rolled
// back before changing any player or machine stack.
func (st *State) labClick(p *player.Player, slot int) {
	idx := slices.Index(labRecipes[:], slot)
	if idx < 0 && slot != labFill && slot != labStop {
		return
	}
	pos, previous := st.pos, st.Lab
	handle := p.H()
	p.Tx().Defer(func(tx *world.Tx) {
		entity, ok := handle.Entity(tx)
		if !ok {
			return
		}
		s, ok := core.Of(tx)
		if !ok || !labStill(s, tx, pos, st) || st.Lab != previous {
			return
		}
		p := entity.(*player.Player)
		var r *machinerecipe.Lab
		switch slot {
		case labFill:
			r = st.Lab
			if r == nil {
				ui.Notify(p, "%s", i18n.T(i18n.Of(p), "lab.none"))
				return
			}
		case labStop:
		default:
			r = &machinerecipe.Labs[idx]
		}
		if msg := st.SelectLab(s, p, r, slot == labFill); msg != "" {
			ui.Notify(p, "%s", i18n.T(i18n.Of(p), msg))
		}
	})
}

// SelectLab changes the recipe and tops up one batch, or fills in bulk.
// Outputs stay in their slots. If inputs cannot be returned, leave the
// current recipe and its progress intact.
func (st *State) SelectLab(s *core.Session, p *player.Player, r *machinerecipe.Lab, bulk bool) string {
	if r != nil && !slices.Contains(LabOpenRecipes(s), r) {
		return "lab.locked"
	}
	if r != st.Lab {
		bag := p.Inventory().Clone(nil)
		for _, slot := range st.Def.Input {
			it, _ := st.Inv().Item(slot)
			if _, err := bag.AddItem(it); err != nil {
				return "menu.item.inventoryFull"
			}
		}
		for i, it := range bag.Slots() {
			old, _ := p.Inventory().Item(i)
			if !old.Equal(it) {
				_ = p.Inventory().SetItem(i, it)
			}
		}
		for _, slot := range st.Def.Input {
			_ = st.Inv().SetItem(slot, item.Stack{})
		}
		st.SetLab(r)
		st.dirty = true
		st.ShowProgress()
	}
	if r != nil {
		st.labDeposit(p, bulk)
	}
	st.drawLab(s)
	return ""
}

// LabOpenRecipes are the recipes whose essence the island's research has
// come to, in table order.
func LabOpenRecipes(s *core.Session) []*machinerecipe.Lab {
	var out []*machinerecipe.Lab
	for i := range machinerecipe.Labs {
		if r := &machinerecipe.Labs[i]; labOpen(s, r) {
			out = append(out, r)
		}
	}
	return out
}

// labStill reports whether the extractor a screen was shown for still
// stands where it did, in the session's world.
func labStill(s *core.Session, tx *world.Tx, pos cube.Pos, st *State) bool {
	m, ok := tx.Block(pos).(Machine)
	return tx.World() == s.World && ok && m.State == st
}

// labOpen reports whether the island's research has come to the essence a
// recipe makes: a research that costs it is done or can be done (or every
// recipe is open).
func labOpen(s *core.Session, r *machinerecipe.Lab) bool {
	if progress.LocalOf(s).RecipesFree {
		return true
	}
	for i := range progress.Tree {
		if rr := &progress.Tree[i]; progress.EssenceCost(rr, r.Out.Kind) > 0 && (progress.Researched(s, rr.ID) || progress.Open(s, rr)) {
			return true
		}
	}
	return false
}

func (st *State) labDeposit(p *player.Player, bulk bool) {
	have := st.LabHave()
	// Each click adds one complete set relative to the scarcest ingredient.
	batches := math.MaxInt
	for _, in := range st.Lab.In {
		batches = min(batches, have[naming.ItemKey(in.Item)]/in.Count)
	}
	for slot, it := range p.Inventory().Slots() {
		if it.Empty() || !st.Accepts(it) {
			continue
		}
		in, _ := st.Lab.Ingredient(it)
		k := naming.ItemKey(it.Item())
		target := st.LabHandCap(it)
		if !bulk {
			target = min(target, (batches+1)*in.Count)
		}
		n := min(it.Count(), target-have[k], st.inputRoom(it))
		if n <= 0 {
			continue
		}
		put(st.Inv(), st.Def.Input, it.Grow(n-it.Count()))
		_ = p.Inventory().SetItem(slot, it.Grow(-n))
		have[k] += n
	}
}

// inputRoom is how many of it the input slots still take.
func (st *State) inputRoom(it item.Stack) int {
	room := 0
	for _, slot := range st.Def.Input {
		cur, _ := st.Inv().Item(slot)
		switch {
		case cur.Empty():
			room += it.MaxCount()
		case cur.Comparable(it):
			room += cur.MaxCount() - cur.Count()
		}
	}
	return room
}
