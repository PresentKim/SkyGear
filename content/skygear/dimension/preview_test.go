package dimension

import "testing"

func TestUpgradePreview(t *testing.T) {
	g := gear{picks: map[string]int{upAttack: 2}}
	for k, want := range map[string]string{upAttack: "120% §7→ §a130%", upSpeed: "100% §7→ §a108%", upHealth: "20 §7→ §a24", upRegen: "0 §7→ §a0.2", upMagnet: "3 §7→ §a3.9"} {
		if got := g.preview(k); got != "§f"+want {
			t.Errorf("%s: %s", k, got)
		}
	}
	if g.picks[upAttack] != 2 || len(g.picks) != 1 {
		t.Fatal("preview changed gear")
	}
}
