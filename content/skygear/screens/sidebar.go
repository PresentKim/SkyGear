package screens

import (
	"fmt"
	"time"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/hud"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/perf"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/expand"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/textfmt"
	"github.com/presentkim/skygear/platform/account"
)

// UpdateBoard refreshes p's HUD: day and play time (and the server load for
// an operator who turned it on) and the quest panel (not while expanding or
// in the second dimension). Rows go out through
// common/hud only when they changed, or right after a join (boardRepeats).
func UpdateBoard(s *core.Session, p *player.Player) {
	total, day, _ := s.Clock.Now()
	lang := i18n.Of(p)
	var b hud.Board
	b.Add(hud.TopLeft, fmt.Sprintf(i18n.T(lang, "sidebar.day"), day, textfmt.PlayTime(lang, total)))
	if showsLoad(s, p) {
		b.Add(hud.TopLeft, perf.Line(s.World))
		if c := perf.ClientLine(p.Name()); c != "" {
			b.Add(hud.TopLeft, c)
		}
	}
	// The quest panel stays off while the island is being expanded and in the
	// second dimension, where the hunt's own panel takes the screen.
	if _, expanding := expand.Of(s, p); !expanding && !core.InArena(p.Position()) && account.On(p, advancement.SettingQuestPanel) {
		b.AddQuest(QuestPanel(s, lang, p.Inventory()))
	}
	if key := b.Key(); Boards.Of(s)[p.H()] != key || time.Now().Before(boardRepeats.Of(s)[p.H()]) {
		Boards.Of(s)[p.H()] = key
		b.Send(p)
	}
}

// nextResearch is the first research in tree order that can be done now.
func nextResearch(s *core.Session) (*progress.Research, bool) {
	for i := range progress.Tree {
		if r := &progress.Tree[i]; progress.Open(s, r) {
			return r, true
		}
	}
	return nil, false
}

func showsLoad(s *core.Session, p *player.Player) bool {
	return s.IsOperator(p) && perf.Shown(p.Name())
}

// UpdateBoards refreshes every player's HUD. It runs every second (the play
// time, the server load and the counts of the cost rows change) and after
// the events that change the quest panel.
func UpdateBoards(s *core.Session, tx *world.Tx) {
	for e := range tx.Players() {
		UpdateBoard(s, e.(*player.Player))
	}
}
