package ui

import (
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

// Quest states of a QuestNode.
const (
	QuestLocked = "locked"
	QuestOpen   = "open"
	QuestDone   = "done"
)

// QuestChapter is a chapter in the list left of the quests: its name and
// icon, the count beside it ("3/12") and what choosing it does. On is the
// chapter shown, New that it has quests tagged new.
type QuestChapter struct {
	Name, Icon, Count string
	On, New           bool
	Run               func(p *player.Player, tx *world.Tx)
}

// QuestNode is a quest on the canvas: its column and row, icon, state and
// tooltip, the quests it follows (Deps, each in the column before) and what
// pressing it does. A Gate is the entrance of a quest of another chapter,
// drawn on a frame of its own. A Via is no quest but a place a line passes on its
// way to a quest further than the next column.
type QuestNode struct {
	ID        string
	Col, Row  int
	Icon, Tip string
	State     string
	Tracked   bool
	New       bool
	Gate, Via bool
	Deps      []string
	Run       func(p *player.Player, tx *world.Tx)
}

// QuestBook is the content of QuestBookMenu. Heading is the text over the
// canvas. Turn is the free row a tree too wide for the canvas goes on under
// (0 for none): the line from a quest above it to one below runs back along it.
type QuestBook struct {
	Chapters []QuestChapter
	Heading  string
	Nodes    []QuestNode
	Turn     int
}

// questData is the data of the quest screen.
type questData struct {
	Bar      []dBarButton   `json:"bar"`
	Title    string         `json:"title"`
	Chapters []questChapter `json:"chapters"`
	Heading  string         `json:"heading"`
	Lines    []questLine    `json:"lines"`
	Nodes    []questNodeD   `json:"nodes"`
}

// questChapter is a chapter of the list; the chapter shown has no id.
type questChapter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Count string `json:"count"`
	On    bool   `json:"on"`
	New   bool   `json:"new"`
}

// questLine is a line from the place at column Col and row From to the one at
// row To of the next column, done when both its ends are. With a Turn it goes
// back along that row to column ToCol instead.
type questLine struct {
	Col   int  `json:"col"`
	From  int  `json:"from"`
	To    int  `json:"to"`
	Turn  int  `json:"turn"`
	ToCol int  `json:"toCol"`
	Open  bool `json:"open"`
	Done  bool `json:"done"`
}

// questNodeD is a quest on the canvas, or a via (Via), which only its line
// is drawn through.
type questNodeD struct {
	ID      string `json:"id"`
	Col     int    `json:"col"`
	Row     int    `json:"row"`
	State   string `json:"state"`
	Tracked bool   `json:"tracked"`
	New     bool   `json:"new"`
	Gate    bool   `json:"gate"`
	Via     bool   `json:"via"`
	Tip     string `json:"tip"`
	Icon    string `json:"icon"`
}

// QuestBookMenu shows a quest book: chapters on the left and the chapter's
// quests on a canvas, each in its cell, with lines from the quests they
// follow. What a quest asks for is a screen of its own (Menu), drawn in the
// same window.
func QuestBookMenu(p *player.Player, title string, b QuestBook, actions ...Option) {
	l := newOreLayout()
	chrome, _ := l.chromeOf(title, actions)
	d := questData{Bar: chrome.Bar, Title: untoken(title), Chapters: []questChapter{}, Heading: b.Heading, Lines: []questLine{}, Nodes: []questNodeD{}}
	for _, c := range b.Chapters {
		ch := questChapter{Name: c.Name, Icon: oreIcon(c.Icon), Count: c.Count, On: c.On, New: c.New}
		if !c.On {
			ch.ID = l.id(c.Run)
		}
		d.Chapters = append(d.Chapters, ch)
	}
	at := map[string]QuestNode{}
	for _, q := range b.Nodes {
		at[q.ID] = q
		n := questNodeD{Col: q.Col, Row: q.Row, State: q.State, Via: q.Via}
		if !q.Via {
			n.ID, n.Tip, n.Icon = l.id(q.Run), q.Tip, oreIcon(q.Icon)
			n.Tracked, n.New, n.Gate = q.Tracked, q.New, q.Gate
		}
		d.Nodes = append(d.Nodes, n)
	}
	for _, q := range b.Nodes {
		for _, id := range q.Deps {
			from, ok := at[id]
			if !ok {
				continue
			}
			ln := questLine{Col: from.Col, From: from.Row, To: q.Row, ToCol: q.Col, Open: q.State == QuestOpen, Done: from.State == QuestDone && q.State == QuestDone}
			if from.Row < b.Turn && b.Turn < q.Row {
				ln.Turn = b.Turn
			} else if from.Col+1 != q.Col {
				continue
			}
			d.Lines = append(d.Lines, ln)
		}
	}
	showScreen(p, l, "quest", d)
}
