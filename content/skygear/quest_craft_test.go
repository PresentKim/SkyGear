package skygear

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/catalog"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/screens"
)

// TestQuestCraftRows: every advancement done by crafting shows what the recipe
// takes instead of words, in every language, once its researches are done.
func TestQuestCraftRows(t *testing.T) {
	registerVanillaRecipes()
	catalog.RegisterMasonryRecipes() // as main does once the server is made
	machinerecipe.ResetCrafters()
	s := testSession(t)
	done := map[string]bool{}
	for i := range progress.Tree {
		done[progress.Tree[i].ID] = true
	}
	progress.StateOf(s.Session).Researched = done
	n := 0
	for i := range advancement.Tree {
		a := &advancement.Tree[i]
		if _, ok := advancement.CraftStep(a); !ok {
			continue
		}
		n++
		progress.StateOf(s.Session).Tracked = a.ID
		for _, lang := range i18n.Languages() {
			q := screens.QuestPanel(s.Session, lang, nil)
			items := 0
			for _, r := range q.Rows {
				if r.Icon != nil {
					items++
				}
			}
			if items == 0 || items < len(q.Rows)-2 || !q.HasProgress || len(q.Rows) > 9 {
				t.Errorf("%s %s: rows %+v", lang, a.ID, q.Rows)
			}
		}
	}
	if n < 50 {
		t.Errorf("only %d advancements are crafted", n)
	}

	row := func(id string, inv *inventory.Inventory) string {
		progress.StateOf(s.Session).Tracked = id
		q := screens.QuestPanel(s.Session, i18n.Default, inv)
		var out []string
		for _, r := range q.Rows {
			out = append(out, r.Left+" "+r.Right)
		}
		return strings.Join(out, "|")
	}
	if got := row("bread", nil); got != "§f제작대에서 조합 §e빵|§f밀 §e0§7/3" {
		t.Errorf("bread %q", got)
	}
	if got := row("chest", nil); !strings.Contains(got, "참나무 판자 §e0§7/8") {
		t.Errorf("chest %q", got)
	}
	if got := row("stone_axe", nil); !strings.Contains(got, "조약돌 §e0§7/3") {
		t.Errorf("stone axe %q", got)
	}
	inv := inventory.New(36, nil)
	_, _ = inv.AddItem(item.NewStack(item.Coal{}, 1))
	_, _ = inv.AddItem(item.NewStack(catalog.Stick, 1))
	if got := row("torch", inv); !strings.Contains(got, "석탄 §a1§7/1") {
		t.Errorf("torch with coal %q", got)
	}
}

// TestQuestResearchIsInTheHint: an advancement whose item is got without a
// research names a guide. Without one the panel would ask for the research of
// a recipe for the item (clay from clay) before the item itself.
func TestQuestResearchIsInTheHint(t *testing.T) {
	for i := range advancement.Tree {
		a := &advancement.Tree[i]
		if a.Research != "" || a.Guide != "" || a.Event {
			continue
		}
		if _, ok := progress.GoalResearch(a); !ok {
			continue
		}
		_, ok := advancement.CraftStep(a)
		for _, st := range advancement.HintSteps(i18n.Default, a) {
			ok = ok || st.Where == i18n.T(i18n.Default, "sidebar.quest.research")
		}
		if !ok {
			t.Errorf("%s asks for a research its hint does not name", a.ID)
		}
	}
}
