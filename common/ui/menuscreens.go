package ui

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/invui"
)

// The screens that have no page of their own in the menu window, drawn with
// the list page's cells and rows.

// board writes cells left to right in rows of cols cells. A row shows while
// its first cell holds something, so a row that is written gets a blank first
// cell when nothing else is there.
type board struct {
	pg   *menuPage
	i    int
	cols int
}

func newBoard(pg *menuPage, cols int) *board { return &board{pg: pg, cols: cols} }

func (b *board) touch() {
	start := b.i - b.i%b.cols
	if start < invui.Cells && b.pg.items[invui.Cell0+start].Empty() {
		b.pg.mark(start, "", invui.KindBlank)
	}
}

func (b *board) slot(s dSlot) {
	b.touch()
	b.pg.cell(b.i, s, invui.KindRow, invui.KindStatic)
	b.i++
}

func (b *board) mini(s dSlot) {
	b.touch()
	b.pg.cell(b.i, s, invui.KindMini, invui.KindMiniView)
	b.i++
}

func (b *board) mark(text, kind string, span int) {
	b.touch()
	b.pg.mark(b.i, text, kind)
	b.i += max(span, 1)
}

func (b *board) skip(n int) {
	b.touch()
	b.i += n
}

// line moves to the start of the next row, unless at the start of one.
func (b *board) line() {
	if b.i%b.cols != 0 {
		b.i += b.cols - b.i%b.cols
	}
}

// at moves to the cell of column c in row r.
func (b *board) at(r, c int) { b.i = r*b.cols + c }

// cells writes a board row (cellsOf); an empty row still takes
// its room.
func (b *board) cells(row []dCell) {
	b.touch()
	for _, c := range row {
		switch c.K {
		case "slot":
			b.slot(*c.Slot)
		case "mini":
			b.mini(*c.Slot)
		case "frame":
			b.mark("", invui.KindFrame, 1)
		case "arrow":
			b.mark("", invui.KindArrow, 1)
		case "text":
			b.mark(ink(c.Text), invui.KindText, c.Span)
		default:
			b.skip(1)
		}
	}
	b.line()
}

// sections writes headed rows of slots.
func (b *board) sections(rows []dSlotRow) {
	for _, r := range rows {
		if r.Heading != "" {
			b.mark(ink(r.Heading), invui.KindHeading, b.cols)
		}
		for _, s := range r.Slots {
			b.slot(s)
		}
		b.line()
	}
}

func listPage(key string, c dChrome, body string) *menuPage {
	pg := newMenuPage(key)
	pg.chrome(c)
	pg.text(invui.SlotBody, "§r"+ink(body))
	return pg
}

func slotMenuPage(v slotMenuData) *menuPage {
	pg := newMenuPage(invui.KeySlotMenu)
	pg.chrome(v.Chrome)
	pg.text(invui.SlotInfo, "§r"+ink(v.Info))
	pg.cell(0, v.Store, invui.KindRow, invui.KindStatic)
	i := 1
	for _, s := range v.Left {
		pg.cell(i, s, invui.KindRow, invui.KindStatic)
		i++
	}
	if len(v.Left) > 0 && len(v.Right) > 0 {
		i++
	}
	for _, s := range v.Right {
		pg.cell(i, s, invui.KindRow, invui.KindStatic)
		i++
	}
	pg.rows(0, v.Items[:min(len(v.Items), invui.SlotMenuRows)])
	return pg
}

func choicePage(v choiceData) *menuPage {
	stats := make([]string, 0, len(v.Stats))
	for _, s := range v.Stats {
		stats = append(stats, s.Label+" "+s.Value)
	}
	body := strings.Join(stats, "§r   ")
	if v.Note != "" {
		body += "\n" + v.Note
	}
	pg := listPage(invui.KeyCards+invui.KeyRows, v.Chrome, body)
	i := 0
	put := func(icon, label, kind, id string) {
		if i < invui.Rows {
			pg.icon(invui.RowIcon0+i, icon, kind)
			pg.button(invui.RowBtn0+i, label, kind, id)
		}
		i++
	}
	newRow := func() {
		if i%invui.CardColumns != 0 {
			i += invui.CardColumns - i%invui.CardColumns
		}
	}
	for _, g := range v.Groups {
		newRow()
		put("", ink(g.Title), invui.KindText, "")
		newRow()
		for _, c := range g.Choices {
			kind := invui.KindRow
			switch {
			case c.On:
				kind += invui.KindChosen
			case c.Dim:
				kind = invui.KindStatic
			}
			put(c.Icon, c.Tip, kind, c.ID)
		}
	}
	newRow()
	pg.rows(i, v.Items)
	return pg
}

func sievePage(v sieveData) *menuPage {
	pg := listPage(invui.KeyBoard+invui.KeyRows, v.Chrome, "")
	b := newBoard(pg, invui.BoardColumns)
	for _, row := range v.Top {
		b.cells(row)
	}
	drops := b.cols - 3
	for _, g := range v.Groups {
		b.slot(g.Head)
		b.mark(ink(g.Name), invui.KindText, b.cols-1)
		for _, r := range g.Recipes {
			b.slot(r.Input)
			b.slot(r.Mesh)
			b.mark("", invui.KindArrow, 1)
			for n, d := range r.Drops {
				if n > 0 && n%drops == 0 {
					b.line()
					b.skip(3)
				}
				b.slot(d)
			}
			b.line()
		}
	}
	pg.rows(0, v.Items)
	return pg
}

func sidesPage(v sidesData) *menuPage {
	pg := newMenuPage(invui.KeySides)
	pg.chrome(v.Chrome)
	pg.mark(invui.SideGuide, ink(v.Guide), "")
	for c, card := range v.Cards {
		if c >= invui.SideCards {
			break
		}
		head := invui.RowIcon0 + c*invui.SideCardRows
		name, kind := card.Name, ""
		if card.Focus {
			name, kind = "§l"+name, invui.KindChosen
		}
		pg.mark(invui.SideName0+c, ink(name), kind)
		if card.None != "" {
			pg.mark(invui.SideNone0+c, "§7"+ink(card.None), "")
		}
		if card.Icon != "" {
			pg.icon(head, card.Icon, invui.KindStatic)
			pg.button(invui.RowBtn0+c*invui.SideCardRows, card.Tip, invui.KindStatic, "")
		}
		for p, port := range card.Ports {
			if p >= invui.SidePorts {
				break
			}
			row := c*invui.SideCardRows + 1 + 2*p
			pg.mark(invui.SideLabel0+c*invui.SidePorts+p, ink(port.Label), "")
			if port.Swatch != nil {
				pg.mark(invui.SideChoice0+c*invui.SidePorts+p, "§7"+ink(port.Swatch.Tip), "")
				pg.icon(invui.RowIcon0+row, swatchIcon(port.Swatch.Colour, port.Swatch.Icon), invui.KindRow)
				pg.button(invui.RowBtn0+row, port.Label+": "+port.Swatch.Tip, invui.KindRow, port.Swatch.ID)
			}
			plus := invui.KindRow
			if port.Plus.On {
				plus += invui.KindChosen
			}
			pg.icon(invui.RowIcon0+row+1, "", plus)
			pg.button(invui.RowBtn0+row+1, "", plus, port.Plus.ID)
		}
	}
	if v.Picker != nil {
		for k, ch := range v.Picker.Choices {
			if k >= invui.SidePalette {
				break
			}
			kind := invui.KindRow
			if ch.On {
				kind += invui.KindChosen
			}
			pg.icon(invui.RowIcon0+invui.SidePalette0+k, swatchIcon(ch.Colour, ch.Icon), kind)
			pg.button(invui.RowBtn0+invui.SidePalette0+k, ch.Tip, kind, ch.ID)
		}
	}
	return pg
}

// swatchIcon is the icon of a choice: a flat square of its colour (the picture
// SideSwatchDir names), or its own icon.
func swatchIcon(colour, icon string) string {
	if colour == "" {
		return icon
	}
	return "tex:" + invui.SideSwatchDir + strings.ToLower(strings.TrimPrefix(colour, "#"))
}

func pickPage(v pickData) *menuPage {
	pg := listPage(invui.KeyPick+invui.KeyRows, v.Chrome, v.Body)
	for i, c := range v.Cards {
		if i >= invui.PickCards {
			break
		}
		kind := invui.KindRow
		switch c.Rarity {
		case "rare":
			kind += invui.KindRare
		case "epic":
			kind += invui.KindEpic
		}
		pg.icon(invui.RowIcon0+i, c.Icon, kind)
		pg.button(invui.RowBtn0+i, c.Title, kind, c.ID)
		pg.text(invui.Cell0+2*i, "§r"+i18n.Plain(c.Tag))
		pg.text(invui.Cell0+2*i+1, "§r"+i18n.Plain(c.Text))
	}
	pg.rows(invui.PickCards, v.Items)
	return pg
}

func resultPage(v resultData) *menuPage {
	head := "§7" + v.Headline
	if v.Win {
		head = "§6" + v.Headline
	}
	pg := listPage(invui.KeyResult+invui.KeyRows, v.Chrome, "")
	pg.text(invui.SlotInfo, "§r"+i18n.Plain(head))
	for i, st := range v.Stars {
		if i >= invui.ResultStars {
			break
		}
		star := "tex:textures/ui/emptyStar"
		if st.On {
			star = "tex:textures/ui/filledStar"
		}
		pg.cell(invui.ResultStar0+i, dSlot{Icon: star, Selected: st.New}, invui.KindRow, invui.KindStatic)
	}
	for i, ln := range v.Lines {
		if i >= invui.ResultLines {
			break
		}
		pg.mark(invui.ResultLine0+2*i, ink(ln.Label), invui.KindText)
		pg.mark(invui.ResultLine0+2*i+1, ink(ln.Value), invui.KindText)
	}
	for i, s := range v.Rewards {
		if i >= invui.ResultRewards {
			break
		}
		pg.cell(invui.ResultReward0+i, s, invui.KindRow, invui.KindStatic)
	}
	pg.rows(0, []dItem{{dButton: v.OK}})
	return pg
}

// equipPage draws a group of equipment slots a row, its heading at the left,
// and the bag under them.
func equipPage(v equipData) *menuPage {
	pg := listPage(invui.KeyBoard+invui.KeyRows, v.Chrome, v.Note)
	b := newBoard(pg, invui.BoardColumns)
	const head = 3
	for _, g := range v.Groups {
		b.mark(ink(g.Heading), invui.KindText, head)
		for _, s := range g.Slots {
			if s.Icon == "" {
				s.Icon = s.Empty
			}
			b.slot(s.dSlot)
		}
		b.line()
	}
	b.sections([]dSlotRow{{Heading: v.BagHeading, Slots: v.Bag}})
	pg.rows(0, v.Items)
	return pg
}

// consoleLines is how many of the newest console lines the menu window shows.
const consoleLines = 12

func consolePage(v consoleData) *menuPage {
	lines := v.Lines[max(0, len(v.Lines)-consoleLines):]
	pg := listPage(invui.KeyMenu+invui.KeyRows, v.Chrome, strings.Join(lines, "\n§r"))
	pg.rows(0, []dItem{{dButton: v.Prompt}})
	return pg
}

func searchPage(v searchData) *menuPage {
	pg := listPage(invui.KeyGrid+invui.KeyRows, v.Chrome, v.Info)
	newBoard(pg, invui.GridColumns).sections(v.Sections)
	text := v.Query
	if text == "" {
		text = "§7" + v.Placeholder
	}
	pg.icon(invui.RowIcon0+invui.RowField, v.Prompt.Icon, invui.KindField)
	pg.button(invui.RowBtn0+invui.RowField, text, invui.KindField, v.Prompt.ID)
	pg.rows(0, v.Items)
	return pg
}

func loadingPage(v loadingData) *menuPage {
	pg := newMenuPage(invui.KeyLoading)
	pg.icon(invui.RowIcon0, v.Icon, invui.KindStatic)
	pg.text(invui.SlotTitle, "§r"+i18n.Plain(v.Title))
	pg.text(invui.SlotInfo, "§r"+i18n.Plain(v.Sub))
	pg.text(invui.SlotBody, "§r"+i18n.Plain(v.Line)+"...")
	pg.text(invui.Cell0, "§r"+i18n.Plain(v.Tip))
	return pg
}

func radialPage(v radialData) *menuPage {
	n := min(max(len(v.Items), 1), invui.RadialItems)
	pg := newMenuPage(invui.KeyRadial + strconv.Itoa(n))
	pg.text(invui.SlotTitle, "§r"+i18n.Plain(v.Title))
	pg.text(invui.SlotBody, "§r"+i18n.Plain(v.Line))
	pg.text(invui.SlotInfo, "§r"+i18n.Plain(v.Info))
	for i, it := range v.Items[:min(len(v.Items), n)] {
		kind, label := invui.KindRow, it.Label
		switch {
		case it.ID == "":
			kind, label = invui.KindStatic, "§7"+label
		case it.On:
			label = "§a" + label
		}
		pg.icon(invui.RowIcon0+i, it.Icon, kind)
		pg.button(invui.RowBtn0+i, label, kind, it.ID)
		pg.text(invui.Cell0+i, "§r"+i18n.Plain(it.Value))
	}
	back, icon := v.Back, "textures/ui/sg/chevron_left"
	if back == "close" {
		back, icon = closeID, "textures/ui/sg/icon_decline"
	}
	pg.icon(invui.RowIcon0+invui.RadialItems, oreIcon(icon), invui.KindRow)
	pg.button(invui.RowBtn0+invui.RadialItems, v.BackTip, invui.KindRow, back)
	return pg
}

// planePage draws the spots as cells on a map, a cell for a spot of the
// smallest size.
// planePage draws the spots as the cells of the square under the camera
// (invui.KeyPlane): a spot one cell wide whose middle is d cells from the
// camera is cell d of the square from its middle.
func planePage(v planeData) *menuPage {
	pg := newMenuPage(invui.KeyPlane)
	if v.Legend != "" {
		pg.text(invui.SlotTitle, "§r"+i18n.Plain(v.Legend))
	}
	if v.Summary != "" {
		pg.text(invui.SlotBody, "§r"+i18n.Plain(v.Summary))
	}
	pg.text(invui.SlotInfo, "§r"+i18n.Plain(v.Info))
	half := invui.PlaneSize / 2
	for _, s := range v.Spots {
		c := int(math.Round((s.At[0]+s.At[2]/2)/invui.PlaneCell)) + half
		r := int(math.Round((s.At[1]+s.At[3]/2)/invui.PlaneCell)) + half
		if c < 0 || r < 0 || c >= invui.PlaneSize || r >= invui.PlaneSize {
			continue
		}
		// Native cursor tooltips read the name directly, without a cell icon prefix.
		kind := invui.KindRow
		if s.On {
			kind = invui.KindChosen
		} else if s.ID == "" {
			kind = invui.KindStatic
		}
		pg.button(invui.Cell0+r*invui.PlaneSize+c, s.Tip, kind, s.ID)
	}
	pg.buttons(0, invui.KindRow, v.Actions[:min(len(v.Actions), invui.PlaneActions)])
	pg.button(invui.RowBtn0+invui.PlaneOK, "", invui.KindStatic, "")
	return pg
}

// questPage draws the quest book on its own page: the chapters down the left
// and the chapter's quests on a dark canvas, a quest a cell, with the lines
// between them through the gaps right of the quests.
func questPage(v questData) *menuPage {
	pg := newMenuPage(invui.KeyQuest)
	pg.chrome(dChrome{Title: v.Title, Bar: v.Bar})
	pg.text(invui.SlotInfo, "§r"+ink(v.Heading))
	for i, ch := range v.Chapters[:min(len(v.Chapters), invui.QuestChapters)] {
		kind := invui.KindRow
		if ch.On {
			kind = invui.KindChosen
		}
		if ch.New {
			kind += invui.KindNew
		}
		pg.icon(invui.RowIcon0+i, ch.Icon, kind)
		pg.button(invui.RowBtn0+i, ch.Name, kind, ch.ID)
		pg.button(invui.RowBtn0+invui.QuestChapters+i, ch.Count, invui.KindText, "")
	}

	w, h := 0, 0
	for _, n := range v.Nodes {
		w, h = max(w, n.Col+1), max(h, n.Row+1)
	}
	left := max(0, (invui.QuestCols-w)/2)
	// The pack adds half a column when integer centring leaves an odd gap.
	if w > 0 && (invui.QuestCols-w)%2 == 1 {
		pg.text(invui.SlotBody, invui.KindBlank)
	}
	// cell is the canvas cell of a place, false for one that does not fit.
	cell := func(col, row int) (int, bool) {
		col = left + col
		return row*invui.QuestCols + col, col >= 0 && col < invui.QuestCols && row >= 0 && row < invui.QuestRows
	}
	// pieces are the pieces of the lines in a cell: a done line lies over
	// the others.
	type pieces [invui.QuestPieces]struct{ drawn, done, open bool }
	lines := map[int]*pieces{}
	draw := func(pt questPart, done, open bool) {
		i, ok := cell(pt.col, pt.row)
		if !ok {
			return
		}
		if lines[i] == nil {
			lines[i] = &pieces{}
		}
		st := &lines[i][pt.piece]
		st.open = st.open || open
		st.drawn, st.done = true, st.done || done
	}
	lanes := questLanes(v.Lines)
	for i, ln := range v.Lines {
		for _, pt := range questPath(ln, lanes[i]) {
			draw(pt, ln.Done, ln.Open)
		}
	}
	// The first cell of a row keeps the row on the page.
	names := map[int]string{}
	for r := range min(h, invui.QuestRows) {
		names[r*invui.QuestCols] = invui.CellFace("", "")
	}
	for _, n := range v.Nodes {
		i, ok := cell(n.Col, n.Row)
		if !ok {
			continue
		}
		if n.Via {
			draw(questPart{n.Col, n.Row, invui.QuestThrough}, n.State == QuestDone, n.State == QuestOpen)
			continue
		}
		pg.cell(i, dSlot{ID: n.ID, Icon: n.Icon, Tip: n.Tip, Selected: n.Tracked}, invui.KindRow, invui.KindStatic)
		if n.Tracked {
			pg.ids[invui.Cell0+i] = n.ID // other screens do not press a chosen cell
		}
		name := pg.items[invui.Cell0+i].CustomName()
		if name == "" {
			continue
		}
		extra := ""
		switch n.State {
		case QuestDone:
			extra = invui.KindDone
		case QuestLocked:
			extra = invui.KindLocked
		}
		if n.Gate {
			extra = invui.KindGate
		}
		if n.New {
			extra += invui.KindNew
		}
		names[i] = name[:invui.FaceBytes] + extra + name[invui.FaceBytes:]
	}
	for i, ps := range lines {
		name := names[i]
		if name == "" {
			name = invui.CellFace("", "")
		}
		marks := ""
		for p, st := range ps {
			if st.open && !st.done {
				marks += invui.QuestOpenLine(invui.QuestPiece(p))
			} else if st.drawn {
				marks += invui.QuestLine(invui.QuestPiece(p), st.done)
			}
		}
		names[i] = name[:invui.FaceBytes] + marks + name[invui.FaceBytes:]
	}
	for i, name := range names {
		it := pg.items[invui.Cell0+i]
		if it.Empty() {
			it = item.NewStack(item.Paper{}, 1)
		}
		pg.items[invui.Cell0+i] = it.WithCustomName(name)
	}
	return pg
}

// questPart is a piece of a line in the canvas cell at a column and row.
type questPart struct {
	col, row int
	piece    invui.QuestPiece
}

// questPath is the pieces of a line that turns in the given lane of the gap
// after its column. A line with a Turn takes the first lane there and in the
// gap before the column it goes back to.
func questPath(ln questLine, lane int) []questPart {
	var out []questPart
	add := func(col, row int, pieces ...invui.QuestPiece) {
		for _, p := range pieces {
			out = append(out, questPart{col, row, p})
		}
	}
	upright := func(col, from, to int, up, down invui.QuestPiece) {
		for r := min(from, to); r < max(from, to); r++ {
			add(col, r, down)
			add(col, r+1, up)
		}
	}
	add(ln.Col, ln.From, invui.QuestOut)
	switch {
	case ln.Turn > 0:
		upright(ln.Col, ln.From, ln.Turn, invui.QuestUp, invui.QuestDown)
		add(ln.Col, ln.Turn, invui.QuestThrough, invui.QuestOut)
		for c := ln.Col - 1; c >= ln.ToCol; c-- {
			add(c, ln.Turn, invui.QuestThrough, invui.QuestOut, invui.QuestMid, invui.QuestIn)
		}
		c := ln.ToCol - 1
		add(c, ln.Turn, invui.QuestMid, invui.QuestIn)
		upright(c, ln.Turn, ln.To, invui.QuestUp, invui.QuestDown)
		add(c, ln.To, invui.QuestMid, invui.QuestIn)
	case lane == 0:
		upright(ln.Col, ln.From, ln.To, invui.QuestUp, invui.QuestDown)
		add(ln.Col, ln.To, invui.QuestMid, invui.QuestIn)
	default:
		add(ln.Col, ln.From, invui.QuestMid)
		upright(ln.Col, ln.From, ln.To, invui.QuestUp2, invui.QuestDown2)
		add(ln.Col, ln.To, invui.QuestIn)
	}
	return out
}

// questLanes picks the lane of each line (questPath). The lines of a quest
// share one, and a quest moves to another lane while that puts fewer pieces on
// those of lines it has no end in common with.
func questLanes(lines []questLine) []int {
	lanes := make([]int, len(lines))
	overlap := func(at questLine, lane int) int {
		mine := map[questPart][]int{}
		for i, ln := range lines {
			if ln.Col == at.Col && ln.From == at.From {
				for _, pt := range questPath(ln, lane) {
					mine[pt] = append(mine[pt], lines[i].To)
				}
			}
		}
		n := 0
		for i, ln := range lines {
			if ln.Col != at.Col || ln.From == at.From {
				continue
			}
			for _, pt := range questPath(ln, lanes[i]) {
				if tos, ok := mine[pt]; ok && !slices.Contains(tos, ln.To) {
					n++
				}
			}
		}
		return n
	}
	for range 4 {
		for i, ln := range lines {
			best, least := lanes[i], overlap(ln, lanes[i])
			for lane := range invui.QuestLanes {
				if n := overlap(ln, lane); n < least {
					best, least = lane, n
				}
			}
			for j, o := range lines {
				if o.Col == ln.Col && o.From == ln.From {
					lanes[j] = best
				}
			}
		}
	}
	return lanes
}
