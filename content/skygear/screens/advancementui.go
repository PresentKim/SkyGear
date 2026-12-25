package screens

import (
	"fmt"
	"strings"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/achievement"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/codex"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/progress"
)

// The advancement screen: a quest book with a chapter per category and its
// tree laid out left to right by the server (advancement.LayoutOf). A parent
// in another chapter is an entrance that leads there; pressing a node opens
// what it asks for in the same window.

// showAdvancements opens the advancement screen on the chapter of the
// advancement done last of those still tagged new, so one whose toast was
// missed is found there; with none tagged, on the chapter of the advancement
// the quest panel follows.
func showAdvancements(s *core.Session, p *player.Player) {
	achievement.Count(p, "adv_view", 1)
	tab := advancement.ChapterStart
	if a, ok := progress.LatestUnseen(s); ok {
		tab = a.Chapter
	} else if a, ok := progress.NextAdvancement(s); ok {
		tab = a.Chapter
	}
	showQuestBook(s, p, tab)
}

// advancementTip is a node's tooltip: its name, coloured by its state, and
// its steps; a locked one also names the parents left.
func advancementTip(s *core.Session, lang string, a *advancement.Advancement) string {
	colour, before := "§7", ""
	switch {
	case progress.Advanced(s, a.ID):
		colour = "§a"
	case progress.AdvancementOpen(s, a):
		colour = "§e"
	default:
		before = "\n" + advancementBefore(s, lang, a)
	}
	return colour + a.Title(lang) + "\n" + strings.Join(stepLines(advSteps(s, lang, a, nil)), "\n") + before
}

// advancementBefore names the parents of an advancement not done yet.
func advancementBefore(s *core.Session, lang string, a *advancement.Advancement) string {
	var names []string
	for _, id := range a.Parents {
		if p, ok := advancement.ByID(id); ok && !progress.Advanced(s, id) {
			names = append(names, p.Title(lang))
		}
	}
	return i18n.T(lang, "advancement.node.before") + strings.Join(names, ", ")
}

// advQuestState is the state of a node in the quest book.
func advQuestState(s *core.Session, a *advancement.Advancement) string {
	switch {
	case progress.Advanced(s, a.ID):
		return ui.QuestDone
	case progress.AdvancementOpen(s, a):
		return ui.QuestOpen
	}
	return ui.QuestLocked
}

// showQuestBook shows the advancement screen on the chapter tab. The NEW tags
// it draws are gone the next time.
func showQuestBook(s *core.Session, p *player.Player, tab advancement.Chapter) {
	b := questBook(s, i18n.Of(p), tab)
	for _, a := range advancement.In(tab) {
		progress.See(s, a.ID)
	}
	ui.QuestBookMenu(p, i18n.T(i18n.Of(p), "advancement.title"), b, s.BackOption(i18n.Of(p)))
}

// inSession is run for the presses made in s's own world.
func inSession(s *core.Session, run func(p *player.Player, tx *world.Tx)) func(p *player.Player, tx *world.Tx) {
	return func(p *player.Player, tx *world.Tx) {
		if tx.World() == s.World {
			run(p, tx)
		}
	}
}

// questBook is the chapters and the tree of the chapter tab.
func questBook(s *core.Session, lang string, tab advancement.Chapter) ui.QuestBook {
	var b ui.QuestBook
	for t := range advancement.ChapterCount {
		done, unseen, list := 0, false, advancement.In(t)
		for _, a := range list {
			if progress.Advanced(s, a.ID) {
				done++
			}
			unseen = unseen || progress.Unseen(s, a.ID)
		}
		name := i18n.T(lang, "advancement.tab."+advancement.ChapterKeys[t])
		b.Chapters = append(b.Chapters, ui.QuestChapter{
			Name: name, Icon: advancement.ChapterIcon(t), Count: fmt.Sprintf("%d/%d", done, len(list)), On: t == tab, New: unseen && t != tab,
			Run: inSession(s, func(p *player.Player, _ *world.Tx) { showQuestBook(s, p, t) }),
		})
		if t == tab {
			b.Heading = fmt.Sprintf(i18n.T(lang, "advancement.progress"), name, done, len(list))
		}
	}
	l := advancement.LayoutOf(tab)
	b.Turn = l.Turn
	for _, a := range l.Order {
		pos := l.Pos[a.ID]
		q := ui.QuestNode{
			ID: a.ID, Col: pos.X, Row: pos.Y, Icon: advancement.Icon(a), Tip: advancementTip(s, lang, a), State: advQuestState(s, a),
			Tracked: progress.StateOf(s).Tracked == a.ID, New: progress.Unseen(s, a.ID),
			Run: inSession(s, func(p *player.Player, _ *world.Tx) { showAdvancement(s, p, a) }),
		}
		for _, id := range a.Parents {
			par, ok := advancement.ByID(id)
			if !ok {
				continue
			}
			from := id
			if par.Chapter != tab {
				from = advancement.GateID(id)
			}
			// A line past the next column goes through its vias, done when
			// the whole line is.
			state := ui.QuestOpen
			if q.State == ui.QuestDone && progress.Advanced(s, id) {
				state = ui.QuestDone
			}
			for _, v := range l.Vias[advancement.ViaKey(from, a.ID)] {
				vp := l.Pos[v]
				b.Nodes = append(b.Nodes, ui.QuestNode{ID: v, Col: vp.X, Row: vp.Y, Via: true, State: state, Deps: []string{from}})
				from = v
			}
			q.Deps = append(q.Deps, from)
		}
		b.Nodes = append(b.Nodes, q)
	}
	for _, g := range l.Gates {
		pos := l.Pos[advancement.GateID(g.ID)]
		b.Nodes = append(b.Nodes, ui.QuestNode{
			ID: advancement.GateID(g.ID), Col: pos.X, Row: pos.Y, Gate: true,
			Icon: advancement.Icon(g), Tip: advancement.GateTip(lang, g), State: advQuestState(s, g),
			Run: inSession(s, func(p *player.Player, _ *world.Tx) { showQuestBook(s, p, g.Chapter) }),
		})
	}
	return b
}

// showAdvancement shows an advancement: its state, its steps with what they
// take, its tips, its item (its
// codex page) and the track button. The back button returns to its chapter.
func showAdvancement(s *core.Session, p *player.Player, a *advancement.Advancement) {
	lang := i18n.Of(p)
	again := func(p *player.Player) { showAdvancement(s, p, a) }
	var state string
	switch {
	case progress.Advanced(s, a.ID):
		state = i18n.T(lang, "advancement.node.done")
	case progress.AdvancementOpen(s, a):
		state = i18n.T(lang, "advancement.node.progress")
	default:
		state = advancementBefore(s, lang, a) + "\n\n§f"
	}
	var opts []ui.Option
	if it, ok := advancement.Stack(a); ok {
		opts = append(opts, s.Opt(fmt.Sprintf(i18n.T(lang, "advancement.node.codex"), naming.ItemName(lang, it)), formicon.Of(it), func(p *player.Player, _ *world.Tx) {
			codex.From(s, p, again, it)
		}))
	}
	if !progress.Advanced(s, a.ID) {
		label := i18n.T(lang, "advancement.node.track")
		if progress.StateOf(s).Tracked == a.ID {
			label = i18n.T(lang, "advancement.node.untrack")
		}
		opts = append(opts, s.Opt(label, formicon.Mission, func(p *player.Player, tx *world.Tx) {
			if progress.StateOf(s).Tracked != a.ID {
				achievement.Count(p, "adv_track", 1)
			}
			progress.Track(s, tx, a)
			again(p)
		}))
	}
	opts = append(opts, ui.Back(i18n.T(lang, "menu.back"), inSession(s, func(p *player.Player, _ *world.Tx) { showQuestBook(s, p, a.Chapter) })))
	body := state + strings.Join(stepLines(advSteps(s, lang, a, p.Inventory())), "\n")
	if tips := advancement.HintTips(lang, a); tips != "" {
		body += "\n\n§7" + tips
	}
	ui.Menu(p, a.Title(lang), body, opts...)
}
