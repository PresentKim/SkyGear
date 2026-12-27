package hud

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/presentkim/skygear/common/internal/slottext"
)

func TestAddQuest(t *testing.T) {
	var b Board
	b.AddQuest(Quest{Icon: block.Stone{}, Kicker: "§e작은 줄", Title: "제목", Progress: 0.25, HasProgress: true, Rows: []QuestRow{
		{Left: "글", Right: "§e오른쪽"}, {Icon: block.Stone{}, Left: "돌", Right: "1/4"},
	}})
	rows := b.Rows()
	if len(rows) != 4 {
		t.Fatalf("rows %q", rows)
	}
	aux, _ := slottext.ItemAux(block.Stone{})
	head := strings.TrimPrefix(rows[0], QuestTitle)
	if got := strings.TrimLeft(head[:iconBytes], "x"); got != strconv.FormatInt(aux, 10) {
		t.Errorf("icon %q, want %d", got, aux)
	}
	if got := head[iconBytes+kickerBytes:]; got != "§f제목" {
		t.Errorf("title %q", got)
	}
	if text := rows[1]; !strings.HasPrefix(text, QuestRows+kindText+"xxxxxxxxxxx0§e오른쪽~") || !strings.HasSuffix(text, "~§f글") {
		t.Errorf("text row %q", text)
	}
	if it := rows[2]; !strings.HasPrefix(it, QuestRows+kindItem) || !strings.Contains(it, "§f1/4~") {
		t.Errorf("item row %q", it)
	}
	if rows[3] != QuestEnd+"c75" {
		t.Errorf("end %q", rows[3])
	}
}

// TestAddQuestKeepsTheEnd: a panel too long for the sidebar loses rows, not
// its bottom edge.
func TestAddQuestKeepsTheEnd(t *testing.T) {
	var b Board
	b.AddQuest(Quest{Title: "a", Rows: make([]QuestRow, 20)})
	if rows := b.Rows(); len(rows) != maxRows || !strings.HasPrefix(rows[maxRows-1], QuestEnd+endPlain) {
		t.Fatalf("rows %q", rows)
	}
}

// TestQuestPackFields: the pack cuts the quest rows where AddQuest puts their
// fields, and knows every marker and kind.
func TestQuestPackFields(t *testing.T) {
	raw, err := os.ReadFile("../../assets/resourcepack/sgui/ui/scoreboards.json")
	if err != nil {
		t.Fatal(err)
	}
	pack := string(raw)
	marker := len(QuestTitle)
	icon := marker + 1 + iconBytes
	want := []int{marker, marker + iconBytes, marker + iconBytes + kickerBytes, marker + 1, icon, icon + rightBytes}
	var got []int
	for _, m := range regexp.MustCompile(`'%\.(\d+)s'`).FindAllStringSubmatch(pack, -1) {
		n, _ := strconv.Atoi(m[1])
		got = append(got, n)
		if !slices.Contains(want, n) {
			t.Errorf("the pack cuts at %d, not at a field's end %v", n, want)
		}
	}
	for _, n := range want {
		if !slices.Contains(got, n) {
			t.Errorf("the pack does not cut at %d", n)
		}
	}
	for _, m := range []string{QuestTitle, QuestRows, QuestEnd, QuestRows + kindText, QuestRows + kindItem, QuestEnd + endBar} {
		if !strings.Contains(pack, fmt.Sprintf("(#player_name_sidebar - '%s')", m)) {
			t.Errorf("the pack does not know the marker %q", m)
		}
	}
}
