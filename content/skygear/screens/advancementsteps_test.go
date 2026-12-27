package screens

import (
	"slices"
	"testing"

	"github.com/presentkim/skygear/common/hud"
)

// TestStepLines: each step is a line of its own with what it is about, the
// ones done in green, then what it needs or what to do.
func TestStepLines(t *testing.T) {
	got := stepLines([]advStep{
		{Where: "연구대에서 연구", About: "화로", Text: "안 보임", Done: true},
		{Where: "제작대에서 조합", About: "화로", Needs: []hud.QuestRow{{Left: "§f조약돌", Right: "§e3§7/8"}}},
		{Where: "화로에서 굽기", Text: "굽습니다", Tell: true},
	})
	want := []string{
		"§a1. 연구대에서 연구 §7· §f화로",
		"§e2. 제작대에서 조합 §7· §f화로",
		"   §f조약돌 §e3§7/8",
		"§e3. 화로에서 굽기",
		"§7굽습니다",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
	if got := stepLines([]advStep{{Where: "a", Text: "b", Tell: true}}); !slices.Equal(got, []string{"§ea", "§7b"}) {
		t.Errorf("a single step is numbered: %q", got)
	}
}
