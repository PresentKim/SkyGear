package hud

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/internal/slottext"
)

// Quest is the quest panel, drawn like an advancement toast: a box with an
// item icon, a small line and the title, the rows under it and a progress bar
// along the bottom.
type Quest struct {
	// Icon is the item in the box's frame; nil for none.
	Icon world.Item
	// Kicker is the small line over the title.
	Kicker, Title string
	Rows          []QuestRow
	// Progress is how much of the bar is filled, 0 to 1; HasProgress shows
	// the bar.
	Progress    float64
	HasProgress bool
}

// QuestRow is one row of the quest panel: a text at the left and one at the
// right. A row with an item has its icon before the left text.
type QuestRow struct {
	Icon        world.Item
	Left, Right string
}

// Byte widths of the fields the pack cuts out of a quest row
// (scoreboards.json; TestQuestPackFields checks them). A field comes after
// the part's marker; the last text takes the rest of the row.
const (
	iconBytes   = 12
	kickerBytes = 60
	rightBytes  = 48
)

// Row kinds of the QuestRows part, after its marker.
const (
	kindText = "t"
	kindItem = "i"
)

// Kinds of the QuestEnd part: with the bar, followed by the percent of it
// that is empty, or without.
const (
	endBar   = "c"
	endPlain = "n"
)

// AddQuest adds the quest panel. Rows past the sidebar's limit are dropped,
// never the panel's last one.
func (b *Board) AddQuest(q Quest) {
	b.Add(QuestTitle, iconField(q.Icon)+slottext.Pad(q.Kicker, kickerBytes)+asText(q.Title))
	if len(q.Rows) == 0 {
		return
	}
	for _, r := range q.Rows {
		if len(b.rows) >= maxRows-1 {
			break
		}
		kind := kindText
		if r.Icon != nil {
			kind = kindItem
		}
		b.Add(QuestRows, kind+iconField(r.Icon)+slottext.Pad(asText(r.Right), rightBytes)+asText(r.Left))
	}
	if !q.HasProgress {
		b.Add(QuestEnd, endPlain)
		return
	}
	filled := int(min(max(q.Progress, 0), 1) * 100)
	b.Add(QuestEnd, fmt.Sprintf("%s%d", endBar, 100-filled))
}

// asText makes s start with a colour code: the client turns a text that
// starts like a number into a number, and a label shows nothing for one.
func asText(s string) string {
	if s == "" || strings.HasPrefix(s, "§") {
		return s
	}
	return "§f" + s
}

// iconField is an item for the client's item renderer (slottext.ItemAux), left
// padded with 'x', so that the client does not read the field as a number
// before the pack has cut it out. No item is 0, air.
func iconField(it world.Item) string {
	var aux int64
	if it != nil {
		aux, _ = slottext.ItemAux(it)
	}
	s := strconv.FormatInt(aux, 10)
	return strings.Repeat("x", iconBytes-len(s)) + s
}
