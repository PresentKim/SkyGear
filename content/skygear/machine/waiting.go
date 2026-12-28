package machine

import (
	"strings"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/recipe"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/wintext"
)

// waitHint explains normal waits without raising an island-wide fault.
func (st *State) waitHint() string {
	switch st.Def.ID {
	case idAutoSieve, idMagicSieve:
		if st.Mesh == "" {
			return "machine.wait.mesh"
		}
	case idFeller:
		if st.LastEmptyScan {
			return "machine.wait.tree"
		}
	case idHarvester:
		if st.LastEmptyScan {
			return "machine.wait.crop"
		}
	}
	return st.waiting
}

// waitLore runs only when a visible status changes.
func (st *State) waitLore(hint string) []wintext.Text {
	var lines []wintext.Text
	add := func(part wintext.Part, n int) {
		if n > 0 {
			lines = append(lines, wintext.Text{wintext.Raw("§7"), part, wintext.Key("machine.wait.short", n)})
		}
	}
	switch st.Def.ID {
	case idWasher:
		if hint == "machine.wait.water" {
			lines = append(lines, wintext.Text{wintext.Key("machine.wait.mb", max(0, washerWater-st.FluidAmt))})
		}
	case idLab:
		if st.Lab != nil {
			for _, in := range machinerecipe.LabMissing(st.Lab, st.LabHave()) {
				add(wintext.Item(item.NewStack(in.Item, 1)), in.Count)
			}
		}
	case idCrafter:
		if st.Recipe == nil {
			return nil
		}
		for _, req := range st.Recipe.Reqs {
			left := req.Count
			for _, slot := range st.Def.Input {
				it, _ := st.Inv().Item(slot)
				if machinerecipe.MatchReq(it, req) {
					left -= it.Count()
				}
			}
			switch need := req.Need.(type) {
			case item.Stack:
				add(wintext.Item(need), left)
			case recipe.ItemTag:
				add(wintext.Raw(strings.TrimPrefix(need.Tag(), "minecraft:")), left)
			}
		}
	case idAlloy:
		a, _ := st.Inv().Item(st.Def.Input[0])
		b, _ := st.Inv().Item(st.Def.Input[1])
		if a.Empty() || b.Empty() {
			break
		}
		for _, r := range machinerecipe.Alloys {
			x, y := item.NewStack(r.A, 1), item.NewStack(r.B, 1)
			if a.Comparable(y) && b.Comparable(x) {
				a, b = b, a
			}
			if a.Comparable(x) && b.Comparable(y) {
				add(wintext.Item(x), r.CountA-a.Count())
				add(wintext.Item(y), r.CountB-b.Count())
				break
			}
		}
	}
	return lines
}
