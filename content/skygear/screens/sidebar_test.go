package screens_test

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/hud"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/catalog"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/screens"
	"github.com/presentkim/skygear/platform/account"
)

// rowsText is the quest panel's rows as text, "left|right" each.
func rowsText(q hud.Quest) string {
	var rows []string
	for _, r := range q.Rows {
		rows = append(rows, r.Left+"|"+r.Right)
	}
	return strings.Join(rows, "\n")
}

func TestQuestCostCountsTheInventory(t *testing.T) {
	s := coretest.Session(t)
	progress.StateOf(s.Session).Researched = map[string]bool{"stick": true}
	progress.StateOf(s.Session).Tracked = "chest"
	r, ok := progress.ByID("chest")
	if !ok || !progress.Open(s.Session, r) {
		t.Fatal("the chest research is not open")
	}
	inv := inventory.New(36, nil)
	_, _ = inv.AddItem(item.NewStack(catalog.OakPlanks, 8))
	q := screens.QuestPanel(s.Session, i18n.Default, inv)
	if len(q.Rows) != 2 || q.Rows[1].Icon == nil || !strings.Contains(q.Rows[1].Right, "§e8§7/32") || q.Progress != 0.25 {
		t.Fatalf("quest %+v", q)
	}
	_, _ = inv.AddItem(item.NewStack(catalog.OakPlanks, 40))
	if q := screens.QuestPanel(s.Session, i18n.Default, inv); !strings.Contains(q.Rows[1].Right, "§a32§7/32") || q.Progress != 1 {
		t.Fatalf("enough planks %+v", q)
	}
}

// TestHUDQuestFollowsAdvancements: the quest panel shows the next
// advancement with the research to do for it and its cost, or the steps of its
// hint without the tips, then the next research once every advancement is done.
func TestHUDQuestFollowsAdvancements(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		panel := func() hud.Quest { return screens.QuestPanel(s.Session, i18n.Default, nil) }
		if q := panel(); !strings.Contains(q.Title, "자연을 파괴하다") || q.Icon == nil || q.HasProgress || len(q.Rows) != 3 || q.Rows[0].Left != "§e손으로 블록 파괴" {
			t.Fatalf("quest %+v", q)
		}
		rt, _ := advancement.ByID("research_table")
		for _, a := range advancement.WithAncestors(rt) {
			progress.Advance(s.Session, tx, a.ID)
		}
		if q := panel(); !strings.Contains(q.Title, "유레카") || len(q.Rows) != 2 || q.Rows[0].Left != "§f연구대에서 연구" || !strings.Contains(q.Rows[1].Right, "0§7/4") || !q.HasProgress {
			t.Fatalf("quest %+v", q)
		}
		sticks, _ := progress.ByID("stick")
		_, _ = p.Inventory().AddItem(item.NewStack(catalog.OakPlanks, 16))
		progress.Do(s.Session, p, tx, sticks)
		progress.CheckHeld(s.Session, tx, advancement.InventoryNames(tx))
		// The first tree runs out about now: growing one comes first.
		if q := panel(); !strings.Contains(q.Title, "자연을 위해 춤을 추다") {
			t.Fatalf("quest after sticks %+v", q)
		}
		progress.Advance(s.Session, tx, advancement.GrowTree)
		if q := panel(); !strings.Contains(q.Title, "돌멩이") {
			t.Fatalf("quest after the tree %+v", q)
		}
		for _, a := range advancement.Tree {
			progress.StateOf(s.Session).Advancements[a.ID] = true
		}
		if q := panel(); !strings.Contains(q.Title, "돌 다지기") || q.Icon == nil {
			t.Fatalf("quest after every advancement %+v", q)
		}
	})
}

// TestQuestShowsResearchStep: an advancement that waits on a research
// behind others shows the research to do now with its cost, and the step after
// the research once that is done.
func TestQuestShowsResearchStep(t *testing.T) {
	s := coretest.Session(t)
	a, _ := advancement.ByID("alloy_smelter")
	g, ok := progress.GoalResearch(a)
	if !ok || g.ID != "alloy_smelter" {
		t.Fatalf("goal %v %v", g, ok)
	}
	step, ok := progress.Step(s.Session, g)
	if !ok || step.ID == g.ID || !progress.Open(s.Session, step) {
		t.Fatalf("step %v %v", step, ok)
	}
	progress.StateOf(s.Session).Tracked = a.ID
	q := screens.QuestPanel(s.Session, i18n.Default, nil)
	if len(q.Rows) < 2 || !strings.Contains(rowsText(q), step.Title(i18n.Default)) {
		t.Fatalf("rows %q", rowsText(q))
	}
	progress.StateOf(s.Session).Researched = map[string]bool{g.ID: true}
	if q := screens.QuestPanel(s.Session, i18n.Default, nil); !strings.HasPrefix(rowsText(q), "§f제작대에서 조합|") {
		t.Fatalf("rows after the research %q", rowsText(q))
	}
}

// TestQuestPanelFits: every advancement fits the panel in every language, with
// its research to do and with it done: its rows within the sidebar's, the
// texts within the fields the pack cuts out.
func TestQuestPanelFits(t *testing.T) {
	s := coretest.Session(t)
	for _, done := range []bool{false, true} {
		progress.StateOf(s.Session).Researched = map[string]bool{}
		for i := range progress.Tree {
			progress.StateOf(s.Session).Researched[progress.Tree[i].ID] = done
		}
		for _, lang := range i18n.Languages() {
			for _, a := range advancement.Tree {
				progress.StateOf(s.Session).Tracked = a.ID
				q := screens.QuestPanel(s.Session, lang, nil)
				if len(q.Rows) == 0 || len(q.Rows) > 9 {
					t.Errorf("%s %s: %d rows", lang, a.ID, len(q.Rows))
				}
				if len(q.Kicker) > 60 {
					t.Errorf("%s %s: small line %q too long", lang, a.ID, q.Kicker)
				}
				for _, r := range q.Rows {
					if len(r.Right) > 48 {
						t.Errorf("%s %s: right text %q too long", lang, a.ID, r.Right)
					}
				}
			}
		}
	}
}

// TestQuestPanelSetting: a player who turns the quest panel off sees no
// quest rows on the HUD.
func TestQuestPanelSetting(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		screens.UpdateBoard(s.Session, p)
		if !strings.Contains(screens.Boards.Of(s.Session)[p.H()], hud.QuestTitle) {
			t.Fatalf("no quest panel by default: %q", screens.Boards.Of(s.Session)[p.H()])
		}
		if on, _ := account.Toggle(p, advancement.SettingQuestPanel); on {
			t.Fatal("the quest panel setting did not turn off")
		}
		defer func() { _, _ = account.Toggle(p, advancement.SettingQuestPanel) }()
		screens.UpdateBoard(s.Session, p)
		if b := screens.Boards.Of(s.Session)[p.H()]; strings.Contains(b, hud.QuestTitle) || strings.Contains(b, hud.QuestRows) {
			t.Fatalf("the quest panel shows while off: %q", b)
		}
	})
}

// TestQuestCountsStarsAndChunks: an advancement done by a number of stars or
// chunks shows how many the island has once no research is left to do for it.
func TestQuestCountsStarsAndChunks(t *testing.T) {
	s := coretest.Session(t)
	progress.StateOf(s.Session).Researched = map[string]bool{"dimension": true}
	for _, c := range []struct{ id, want string }{{advancement.Wave5, "0§7/9"}, {advancement.Chunks8, "9§7/16"}} {
		progress.StateOf(s.Session).Tracked = c.id
		q := screens.QuestPanel(s.Session, i18n.Default, nil)
		if last := q.Rows[len(q.Rows)-1]; !strings.HasSuffix(last.Right, c.want) || !q.HasProgress {
			t.Fatalf("%s rows %q", c.id, rowsText(q))
		}
	}
}
