package skygear

import (
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"

	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/sgitem"
)

// fillLab puts the ingredients of a recipe, times sets of them, in the input slots.
func fillLab(st *machine.State, r machinerecipe.Lab, sets int) {
	for i, in := range r.In {
		_ = st.Inv().SetItem(st.Def.Input[i], item.NewStack(in.Item, in.Count*sets))
	}
}

// TestLabScreen: the screen lists the essences the research has come to;
// starting one puts its ingredients in from the inventory (and nothing else),
// stopping returns unused materials, preserves the output and
// lets the extractor take nothing.
func TestLabScreen(t *testing.T) {
	s := testSession(t)
	loadAround(s)
	st := placeTestMachine(s, machinePos, machine.KindLab)
	conduit, _ := progress.ByID("energy_conduit")
	progress.StateOf(s.Session).Researched = map[string]bool{}
	for _, id := range conduit.Needs {
		progress.StateOf(s.Session).Researched[id] = true
	}
	h := spawnPlayer(s)
	withPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		open := machine.LabOpenRecipes(s.Session)
		if len(open) != 1 || open[0].Out.Kind != sgitem.EssenceEngineering {
			t.Fatalf("%d essences open, want the essence of engineering", len(open))
		}
		_, _ = p.Inventory().AddItem(item.NewStack(item.GlassBottle{}, 5))
		_, _ = p.Inventory().AddItem(item.NewStack(item.IronIngot{}, 200))
		_, _ = p.Inventory().AddItem(item.NewStack(item.RedstoneWire{}, 7))
		_, _ = p.Inventory().AddItem(item.NewStack(item.Diamond{}, 3))
		if st.SelectLab(s.Session, p, &machinerecipe.Labs[1], false) == "" || st.Lab != nil {
			t.Fatal("locked recipe selected")
		}
		if msg := st.SelectLab(s.Session, p, open[0], false); msg != "" {
			t.Fatal(msg)
		}
		if countIn(p, item.GlassBottle{}) != 4 || countIn(p, item.RedstoneWire{}) != 5 {
			t.Fatal("expected one batch")
		}
		st.Progress = 10
		st.SelectLab(s.Session, p, open[0], true)
		if st.Progress != 10 {
			t.Fatal("refill reset progress")
		}
		have := st.LabHave()
		if st.Lab == nil || have[naming.ItemKey(item.GlassBottle{})] != 5 || have[naming.ItemKey(item.RedstoneWire{})] != 7 || have[naming.ItemKey(item.Diamond{})] != 0 {
			t.Fatalf("chosen %v, holds %v", st.Lab != nil, have)
		}
		if n := have[naming.ItemKey(item.IronIngot{})]; n != st.LabHandCap(item.NewStack(item.IronIngot{}, 1)) {
			t.Fatalf("holds %d iron, want the hand cap", n)
		}
		_ = st.Inv().SetItem(st.Def.Output[0], item.NewStack(sgitem.ResearchEssence{Kind: sgitem.EssenceEngineering}, 4))
		st.SelectLab(s.Session, p, nil, false)
		if machine.OutputCount(st, open[0].Out) != 4 {
			t.Fatal("stop removed output")
		}
		if st.Lab != nil || len(st.LabHave()) != 0 || countIn(p, item.GlassBottle{}) != 5 || countIn(p, item.IronIngot{}) != 200 {
			t.Fatalf("stopped: chosen %v, holds %v, bottles %d, iron %d", st.Lab != nil, st.LabHave(), countIn(p, item.GlassBottle{}), countIn(p, item.IronIngot{}))
		}
		if st.Insert(item.NewStack(item.GlassBottle{}, 1)) {
			t.Fatal("a stopped lab takes a glass bottle")
		}
	})
}

// countIn counts the items of a kind in p's inventory.
func countIn(p *player.Player, it world.Item) int {
	n := 0
	for _, st := range p.Inventory().Items() {
		if naming.ItemKey(st.Item()) == naming.ItemKey(it) {
			n += st.Count()
		}
	}
	return n
}

func TestLabSwitchNeedsRoom(t *testing.T) {
	s := testSession(t)
	loadAround(s)
	st := placeTestMachine(s, machinePos, machine.KindLab)
	progress.LocalOf(s.Session).RecipesFree = true
	first, next := &machinerecipe.Labs[0], &machinerecipe.Labs[2]
	st.SetLab(first)
	fillLab(st, *first, 1)
	st.Progress = 60
	withPlayer(t, s, spawnPlayer(s), func(p *player.Player, tx *world.Tx) {
		for i := range p.Inventory().Size() {
			_ = p.Inventory().SetItem(i, item.NewStack(item.Diamond{}, 64))
		}
		for _, r := range []*machinerecipe.Lab{next, nil} {
			if st.SelectLab(s.Session, p, r, false) != "menu.item.inventoryFull" || st.Progress != 60 || st.Lab != first || len(st.LabHave()) != 3 {
				t.Fatal("full backpack lost ingredients or progress")
			}
		}
		for i := range 3 {
			_ = p.Inventory().SetItem(i, item.Stack{})
		}
		if err := st.SelectLab(s.Session, p, next, false); err != "" {
			t.Fatal(err)
		}
		if st.Lab != next || st.Progress != 0 || countIn(p, item.IronIngot{}) != 1 || countIn(p, item.RedstoneWire{}) != 2 || st.LabHave()[naming.ItemKey(item.GlassBottle{})] != 1 {
			t.Fatal("incorrect ingredient transfer")
		}
		for _, slot := range []int{3, 21, 22, 27, 33} {
			it, _ := st.Inv().Item(slot)
			if it.Empty() || st.Role(slot) != machine.RoleNone || st.SlotAccepts(slot, item.NewStack(item.GlassBottle{}, 1)) {
				t.Fatalf("unprotected display slot %d", slot)
			}
		}
	})
}
