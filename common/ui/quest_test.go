package ui

import (
	"strings"
	"testing"

	"github.com/presentkim/skygear/common/invui"
)

// questCanvas is the page of the quest book b.
func questCanvas(b QuestBook) *menuPage {
	var pg *menuPage
	defer capture(func(_ *oreLayout, root any) { pg = questPage(root.(map[string]any)["data"].(questData)) })()
	QuestBookMenu(nil, "q", b)
	return pg
}

// questMarks is the name of the canvas cell at col and row.
func questMarks(pg *menuPage, col, row int) string {
	return pg.items[invui.Cell0+row*invui.QuestCols+col].CustomName()
}

// TestQuestLines: a line goes out of its quest, along the lane, through the
// vias and into the next quest, green only where both its ends are done.
func TestQuestLines(t *testing.T) {
	pg := questCanvas(QuestBook{Nodes: []QuestNode{
		{ID: "a", Col: 0, Row: 0, State: QuestDone, Run: nopRun},
		{ID: "b", Col: 1, Row: 0, State: QuestDone, Deps: []string{"a"}, Run: nopRun},
		{ID: "v", Col: 1, Row: 2, State: QuestLocked, Via: true, Deps: []string{"a"}},
		{ID: "c", Col: 2, Row: 2, State: QuestLocked, Deps: []string{"v"}, Run: nopRun},
	}})
	// Three columns leave one free between them: a's lines turn in the lane
	// beside it.
	left := (invui.QuestCols - 5) / 2
	line := invui.QuestLine
	for _, c := range []struct {
		col, row int
		want     []string
	}{
		{0, 0, []string{line(invui.QuestOut, true), line(invui.QuestIn, true), line(invui.QuestDown, false)}},
		{0, 1, []string{line(invui.QuestUp, false), line(invui.QuestDown, false)}},
		{0, 2, []string{line(invui.QuestIn, false), line(invui.QuestUp, false)}},
		{1, 0, []string{line(invui.QuestThrough, true), line(invui.QuestOut, true), line(invui.QuestIn, true)}},
		{1, 2, []string{line(invui.QuestThrough, false), line(invui.QuestOut, false), line(invui.QuestIn, false)}},
		{2, 0, nil},
		{2, 2, []string{line(invui.QuestThrough, false), line(invui.QuestOut, false), line(invui.QuestIn, false)}},
		{4, 2, nil},
	} {
		name := questMarks(pg, left+c.col, c.row)
		if n := strings.Count(name, "§z§7"); n != len(c.want) {
			t.Errorf("cell %d,%d has %d pieces, want %d: %q", c.col, c.row, n, len(c.want), name)
		}
		for _, w := range c.want {
			if !strings.Contains(name, w) {
				t.Errorf("cell %d,%d = %q, want %q", c.col, c.row, name, w)
			}
		}
	}
	if len(questMarks(pg, 0, 1)) != invui.FaceBytes {
		t.Error("the first cell of a row must keep the row on the page")
	}
}

// TestQuestMarks: a quest's cell says its state, what is new and tracked, and
// is pressed even while tracked; a chapter shown is not pressed.
func TestQuestMarks(t *testing.T) {
	pg := questCanvas(QuestBook{
		Chapters: []QuestChapter{{Name: "a", On: true, New: true, Run: nopRun}, {Name: "b", Run: nopRun}},
		Nodes: []QuestNode{
			{ID: "a", Row: 0, State: QuestDone, New: true, Tip: "t", Run: nopRun},
			{ID: "b", Row: 1, State: QuestLocked, Tracked: true, Tip: "t", Run: nopRun},
			{ID: "c", Row: 2, State: QuestOpen, Gate: true, Tip: "t", Run: nopRun},
		},
	})
	left := (invui.QuestCols - 1) / 2
	for row, want := range [][]string{{invui.KindDone, invui.KindNew}, {invui.KindLocked, invui.KindChosen}, {invui.KindGate}} {
		name := questMarks(pg, left, row)
		for _, k := range []string{invui.KindDone, invui.KindNew, invui.KindLocked, invui.KindChosen, invui.KindGate} {
			has := false
			for _, w := range want {
				has = has || w == k
			}
			if strings.Contains(name, k) != has {
				t.Errorf("row %d: %q has %q: %v, want %v", row, name, k, !has, has)
			}
		}
		if pg.ids[invui.Cell0+row*invui.QuestCols+left] == "" {
			t.Errorf("row %d is not pressed", row)
		}
	}
	if pg.ids[invui.RowBtn0] != "" || pg.ids[invui.RowBtn0+1] == "" {
		t.Error("only the chapter not shown is pressed")
	}
	if !strings.Contains(pg.items[invui.RowIcon0].CustomName(), invui.KindNew) {
		t.Error("the chapter has no new tag")
	}
}

// TestQuestLanes: two quests whose lines would run over each other take lanes
// of their own where there is a free column.
func TestQuestLanes(t *testing.T) {
	lines := []questLine{{Col: 0, From: 0, To: 2}, {Col: 0, From: 1, To: 3}}
	if l := questLanes(lines, 2); l[0] == l[1] {
		t.Errorf("both lines in lane %d", l[0])
	}
}

// TestCellNameEnds: a cell's name ends in a zero character, before what the
// client adds of the item itself.
func TestCellNameEnds(t *testing.T) {
	pg := newMenuPage(invui.KeyGrid)
	pg.cell(0, dSlot{ID: "a", Icon: "tex:x", Tip: "tip"}, invui.KindRow, invui.KindStatic)
	if name := pg.items[invui.Cell0].CustomName(); !strings.HasSuffix(name, "tip\x00") {
		t.Errorf("name %q", name)
	}
}
