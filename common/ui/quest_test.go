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

// wantPieces checks that the canvas of pg draws just the pieces want, by
// column and row.
func wantPieces(t *testing.T, pg *menuPage, want map[[2]int][]string) {
	t.Helper()
	for row := range invui.QuestRows {
		for col := range invui.QuestCols {
			name, cell := questMarks(pg, col, row), want[[2]int{col, row}]
			if n := strings.Count(name, "§z§7") + strings.Count(name, "§z§4"); n != len(cell) {
				t.Errorf("cell %d,%d has %d pieces, want %d: %q", col, row, n, len(cell), name)
			}
			for _, w := range cell {
				if !strings.Contains(name, w) {
					t.Errorf("cell %d,%d = %q, want %q", col, row, name, w)
				}
			}
		}
	}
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
	left := (invui.QuestCols - 3) / 2
	line := invui.QuestLine
	wantPieces(t, pg, map[[2]int][]string{
		{left, 0}:     {line(invui.QuestOut, true), line(invui.QuestMid, true), line(invui.QuestIn, true), line(invui.QuestDown, false)},
		{left, 1}:     {line(invui.QuestUp, false), line(invui.QuestDown, false)},
		{left, 2}:     {line(invui.QuestMid, false), line(invui.QuestIn, false), line(invui.QuestUp, false)},
		{left + 1, 2}: {line(invui.QuestThrough, false), line(invui.QuestOut, false), line(invui.QuestMid, false), line(invui.QuestIn, false)},
	})
	if len(questMarks(pg, 0, 1)) != invui.FaceBytes {
		t.Error("the first cell of a row must keep the row on the page")
	}
}

// TestQuestTurn: the line between the parts of a folded tree goes down to the
// free row, back along it and down left of the quest it leads to.
func TestQuestTurn(t *testing.T) {
	pg := questCanvas(QuestBook{Turn: 1, Nodes: []QuestNode{
		{ID: "a", Col: invui.QuestCols - 1, Row: 0, Run: nopRun},
		{ID: "b", Col: invui.QuestCols - 2, Row: 2, Deps: []string{"a"}, Run: nopRun},
	}})
	last := invui.QuestCols - 1
	line := func(p invui.QuestPiece) string { return invui.QuestLine(p, false) }
	wantPieces(t, pg, map[[2]int][]string{
		{last, 0}:     {line(invui.QuestOut), line(invui.QuestDown)},
		{last, 1}:     {line(invui.QuestThrough), line(invui.QuestOut), line(invui.QuestUp)},
		{last - 1, 1}: {line(invui.QuestThrough), line(invui.QuestOut), line(invui.QuestMid), line(invui.QuestIn)},
		{last - 2, 1}: {line(invui.QuestMid), line(invui.QuestIn), line(invui.QuestDown)},
		{last - 2, 2}: {line(invui.QuestUp), line(invui.QuestMid), line(invui.QuestIn)},
	})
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
// of their own.
func TestQuestLanes(t *testing.T) {
	lines := []questLine{{Col: 0, From: 0, To: 2}, {Col: 0, From: 1, To: 3}}
	if l := questLanes(lines); l[0] == l[1] {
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

func TestAvailableQuestPath(t *testing.T) {
	pg := questCanvas(QuestBook{Nodes: []QuestNode{
		{ID: "a", State: QuestDone, Run: nopRun},
		{ID: "b", Col: 1, State: QuestOpen, Deps: []string{"a"}, Run: nopRun},
	}})
	wantPieces(t, pg, map[[2]int][]string{{(invui.QuestCols - 2) / 2, 0}: {invui.QuestOpenLine(invui.QuestOut), invui.QuestOpenLine(invui.QuestMid), invui.QuestOpenLine(invui.QuestIn)}})
}

func TestQuestHalfColumn(t *testing.T) {
	for w := 1; w <= invui.QuestCols; w++ {
		pg := questCanvas(QuestBook{Nodes: []QuestNode{{ID: "end", Col: w - 1, Run: nopRun}}})
		pad := !pg.items[invui.SlotBody].Empty()
		if pad != ((invui.QuestCols-w)%2 == 1) {
			t.Fatal(w, pad)
		}
		if pg.ids[invui.Cell0+(invui.QuestCols-w)/2+w-1] == "" {
			t.Fatal("lost last node", w)
		}
	}
}
