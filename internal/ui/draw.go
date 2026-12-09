package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/gokberkgunes/belgi"
	"github.com/gokberkgunes/belgi/term"

	"gungen/internal/config"
	"gungen/internal/state"
)

var (
	strong    = term.Style{Bold: true}
	muted     = term.Style{Dim: true}
	accent    = term.Style{FG: term.Idx(6), Bold: true}
	positive  = term.Style{FG: term.Idx(2)}
	warning   = term.Style{FG: term.Idx(3)}
	danger    = term.Style{FG: term.Idx(1), Bold: true}
	border    = term.Style{FG: term.Idx(8)}
	selection = term.Idx(238)
)

func (a *app) draw(width, height int) []term.Line {
	if width < 1 || height < 1 {
		return nil
	}
	out := make([]term.Line, height)
	out[0] = a.header(width)
	if height < 5 || width < 10 {
		return out
	}

	var frame []term.Line
	var hints string
	switch {
	case a.form != nil:
		frame, hints = a.drawForm(width, height-2)
	case a.prompt != nil:
		frame, hints = a.drawPrompt(width, height-2)
	case a.remove.ID != 0:
		frame = belgi.Frame(width, height-2, 0, term.Text("Delete "+a.remove.Kind+"?", strong),
			[]term.Line{term.Text(a.remove.Title, term.Plain)}, nil, border)
		hints = "y delete · n / Esc cancel"
	case a.help:
		frame = a.drawHelp(width, height-2)
		hints = "j/k scroll · Esc close"
	default:
		a.drawView(out, width)
		return out
	}
	copy(out[1:], frame)
	if a.notice != "" {
		hints = a.notice
	}
	out[height-1] = belgi.Fit(term.Text(hints, a.noticeStyle()), width)
	return out
}

func (a *app) header(width int) term.Line {
	labels := [...]string{"1 Month", "2 Week", "3 Kanban", "4 Planner"}
	switch {
	case width < 19:
		labels = [...]string{"1", "2", "3", "4"}
	case width < 33:
		labels = [...]string{"1 Mo", "2 Wk", "3 Kb", "4 Pl"}
	}
	var tabs term.Line
	for i, name := range labels {
		style := muted
		if view(i) == a.view {
			style = accent
			if a.focused {
				style.BG = selection
			}
		}
		if width >= 42 {
			tabs = append(tabs, term.Seg{Text: " "}, term.Seg{Text: " " + name + " ", St: style})
		} else {
			if i > 0 {
				tabs = append(tabs, term.Seg{Text: " "})
			}
			tabs = append(tabs, term.Seg{Text: name, St: style})
		}
	}

	contextLabel := a.viewContext()
	context := term.Text(contextLabel+" ", muted)
	available := width - belgi.Width(tabs)
	showContext := contextLabel != "" && available > belgi.Width(context)+1
	if showContext {
		available -= belgi.Width(context) + 1
	}
	if query := a.query[a.view]; query != "" && available >= 4 {
		tabs = append(tabs, clipLine(term.Text("  /"+query, warning), available)...)
	}
	if showContext {
		return belgi.Spread(tabs, context, width)
	}
	return belgi.Fit(tabs, width)
}

func (a *app) viewContext() string {
	switch a.view {
	case week:
		first := weekBeginning(a.day, a.cfg.WeekStart)
		last := first.AddDate(0, 0, 6)
		start, end := first.Format(state.DateFormat), last.Format(state.DateFormat)
		if !validYear(first) {
			start = "0001-01-01"
		}
		if !validYear(last) {
			end = "9999-12-31"
		}
		return start + " – " + end
	case kanban:
		return "New tasks · " + a.day.Format(state.DateFormat)
	case planner:
		return ""
	default:
		return a.day.Format("January 2006")
	}
}

// cells returns the dates in week order, or the Kanban statuses.
// Empty keys are unoccupied spaces at the edges of a calendar grid.
func (a *app) cells() (columns int, keys []string) {
	if a.view == kanban {
		return len(boardStatuses), boardStatuses[:]
	}
	const daysPerWeek = 7
	start, count := weekBeginning(a.day, a.cfg.WeekStart), daysPerWeek
	if a.view != week {
		first := a.day.AddDate(0, 0, 1-a.day.Day())
		start = weekBeginning(first, a.cfg.WeekStart)
		days := first.AddDate(0, 1, -1).Day()
		count = (weekdayColumn(first.Weekday(), a.cfg.WeekStart) + days + daysPerWeek - 1) / daysPerWeek * daysPerWeek
	}
	keys = make([]string, count)
	for i := range keys {
		day := start.AddDate(0, 0, i)
		if validYear(day) && (a.view == week || day.Month() == a.day.Month()) {
			keys[i] = day.Format(state.DateFormat)
		}
	}
	return daysPerWeek, keys
}

func (a *app) drawView(out []term.Line, width int) {
	if a.view == planner {
		copy(out[1:len(out)-2], a.drawPlanner(width, len(out)-3))
	} else {
		a.drawCalendarGrid(out, width)
	}
	out[len(out)-2] = clipLine(a.statusLine(), width)
	out[len(out)-1] = a.shortcuts(width)
}

func (a *app) drawCalendarGrid(out []term.Line, width int) {
	columns, keys := a.cells()
	bands := len(keys) / columns
	columnSpace := width - columns - 2
	weekSpace := len(out) - 5 - bands
	if limit := a.cfg.MonthCellHeight; a.view == month && limit > 0 && limit <= weekSpace/bands {
		weekSpace = limit * bands
	}
	minWidth := 3
	if a.view == kanban {
		minWidth = 5
	}
	a.itemRows = 0
	if columnSpace/columns < minWidth || weekSpace/bands < 1 {
		out[1] = belgi.Fit(term.Text("Terminal too small · enlarge it or switch views", muted), width)
	} else {
		a.drawGrid(out, keys, gridSizes(columnSpace, columns), gridSizes(weekSpace, bands))
	}
}

func (a *app) shortcuts(width int) term.Line {
	perView := [...][][2]string{
		{{"h/l", "day"}, {"j/k", "week"}, {"J/K", "item"}, {"[/]", "month"}},
		{{"h/l", "day"}, {"j/k", "item"}, {"[/]", "week"}},
		{{"h/l", "column"}, {"j/k", "task"}, {"H/L", "status"}},
		{{"h/l", "day"}, {"j/k", "week"}, {"J/K", "item"}, {"[/]", "month"}},
	}
	common := [][2]string{{"a", "task"}, {"m", "appointment"}, {"x", "delete"}, {"t", "today"}, {"Tab", "view"}}
	help := term.Line{{Text: "?", St: strong}, {Text: " help ", St: muted}}
	available := width - belgi.Width(help) - 1
	left := term.Line{{Text: " "}}
	for _, hint := range append(perView[a.view], common...) {
		if belgi.Width(left)+term.Width(hint[0])+term.Width(hint[1])+3 > available {
			break
		}
		left = append(left, term.Seg{Text: hint[0], St: strong}, term.Seg{Text: " " + hint[1] + "  ", St: muted})
	}
	return belgi.Spread(left, help, width)
}

func gridSizes(space, count int) []int {
	sizes := make([]int, count)
	for i := range sizes {
		sizes[i] = space / count
		if i < space%count {
			sizes[i]++
		}
	}
	return sizes
}

func (a *app) drawGrid(out []term.Line, keys []string, widths, heights []int) {
	if a.view != kanban {
		days := term.Line{{Text: " "}}
		narrowest := widths[len(widths)-1]
		fullNames := len("Wednesday")+a.cellPadding(narrowest) <= narrowest
		for column, width := range widths {
			weekday := time.Weekday((int(a.cfg.WeekStart) + column) % 7)
			name := weekday.String()
			padding := a.cellPadding(width)
			if !fullNames {
				name = name[:3]
			}
			style := term.Plain
			if weekday == a.day.Weekday() {
				style = accent
			}
			days = append(days, term.Seg{Text: strings.Repeat(" ", padding) + name +
				strings.Repeat(" ", width-len(name)-padding+1), St: style})
		}
		out[1] = days
	}
	columns := len(widths)
	alignRight := a.datePosition() == config.DateBorderRight
	row := 2
	for band, height := range heights {
		cells := make([][]term.Line, columns)
		labels := make([]term.Line, columns)
		for i, width := range widths {
			cells[i], labels[i] = a.drawCell(keys[band*columns+i], width, height)
		}
		if band == 0 {
			out[row] = gridRule(widths, "┌", "┬", "┐", labels, alignRight)
		} else {
			out[row] = gridRule(widths, "├", "┼", "┤", labels, alignRight)
		}
		row++
		for i := 0; i < height; i++ {
			line := term.Line{{Text: "│", St: border}}
			for _, cell := range cells {
				line = append(line, cell[i]...)
				line = append(line, term.Seg{Text: "│", St: border})
			}
			out[row+i] = line
		}
		row += height
	}
	out[row] = gridRule(widths, "└", "┴", "┘", nil, false)
}

// gridRule draws a horizontal grid line. Each column may carry a label,
// such as the day number of the cell below the rule.
func gridRule(widths []int, left, join, right string, labels []term.Line, alignRight bool) term.Line {
	line := term.Line{{Text: left, St: border}}
	for i, width := range widths {
		if i > 0 {
			line = append(line, term.Seg{Text: join, St: border})
		}
		var label term.Line
		if i < len(labels) {
			label = labels[i]
		}
		line = append(line, ruleLabel(label, width, alignRight)...)
	}
	return append(line, term.Seg{Text: right, St: border})
}

// ruleLabel sets a label into one column of a grid line, as "─ 08 ─────".
// In narrow columns it drops the hidden-item count, then the spacing.
func ruleLabel(label term.Line, width int, alignRight bool) term.Line {
	if belgi.Width(label)+3 > width && len(label) > 1 {
		label = label[:1]
	}
	labelWidth := belgi.Width(label)
	if labelWidth == 0 || labelWidth > width {
		return term.Line{{Text: strings.Repeat("─", width), St: border}}
	}
	lead, gap := 0, ""
	if labelWidth+3 <= width {
		lead, gap = 1, " "
	}
	trail := width - labelWidth - lead - 2*len(gap)
	if alignRight {
		lead, trail = trail, lead
	}
	line := term.Line{{Text: strings.Repeat("─", lead), St: border}, {Text: gap}}
	line = append(line, label...)
	return append(line, term.Seg{Text: gap}, term.Seg{Text: strings.Repeat("─", trail), St: border})
}

func (a *app) cellPadding(width int) int {
	if a.view == month && width >= 8 {
		return 1
	}
	return 0
}

// datePosition is where calendar cells show their day number. Kanban
// columns always give their status heading its own line.
func (a *app) datePosition() config.DatePosition {
	if a.view == kanban {
		return config.DateLine
	}
	return a.cfg.DatePosition
}

func (a *app) dateStyle(key string, selected bool) term.Style {
	if selected || key == a.today.Format(state.DateFormat) {
		return accent
	}
	return term.Style{FG: a.cfg.DateColor, Bold: true}
}

// drawCell returns the rows of one grid cell. With a border date position
// it also returns the date label for the grid line above the cell.
func (a *app) drawCell(key string, width, height int) (rows []term.Line, label term.Line) {
	list := a.itemsFor(key)
	selected := key == a.currentKey()
	focused := selected && a.focused
	cursor := belgi.Cursor{}
	if selected {
		cursor = a.cursor
	}
	padding := a.cellPadding(width)
	position := a.datePosition()
	visible := height
	if position == config.DateLine {
		visible--
	}
	canWrap := a.view == month && visible >= 3
	entries := make([][]term.Line, len(list))
	var linesNeeded int
	for i, it := range list {
		line := itemLine(it, a.view == kanban, false)
		entries[i] = []term.Line{line}
		if canWrap {
			entries[i] = wrapMonthEntry(line, width-2*padding)
		}
		linesNeeded += len(entries[i])
	}
	showOverflow := linesNeeded > visible && visible > 1
	if showOverflow {
		visible--
	}
	start, end := cellWindow(&cursor, entries, visible)
	if selected {
		a.cursor, a.itemRows = cursor, end-start
	}

	var heading term.Line
	switch {
	case a.view == kanban:
		style := strong
		name := "Todo"
		switch key {
		case state.Doing:
			style, name = warning, "Doing"
		case state.Done:
			style, name = positive, "Done"
		default:
			if selected {
				style = accent
			}
		}
		style.Bold = true
		heading = term.Line{{Text: name, St: style}, {Text: fmt.Sprintf(" (%d)", len(list)), St: muted}}
	case key != "":
		heading = term.Text(key[8:], a.dateStyle(key, selected))
		if hidden := len(list) - (end - start); !showOverflow && hidden > 0 {
			heading = append(heading, term.Seg{Text: fmt.Sprintf(" +%d", hidden), St: muted})
		}
	}

	// Collect each row's content first: corner positions share a row with
	// an entry, so the date is only placed once the rows are known.
	lines := make([]term.Line, 0, height)
	marked := make([]bool, 0, height)
	add := func(line term.Line, mark bool) {
		lines, marked = append(lines, line), append(marked, mark)
	}
	if position == config.DateLine {
		add(heading, false)
	}
	for i := start; i < end; i++ {
		for _, line := range entries[i] {
			add(line, focused && i == cursor.Index)
		}
	}
	if showOverflow {
		hidden := len(list) - (end - start)
		text := fmt.Sprintf("+%d more", hidden)
		if term.Width(text) > width-2*padding {
			text = fmt.Sprintf("+%d", hidden)
		}
		add(term.Text(text, muted), false)
	}
	for len(lines) < height {
		add(nil, false)
	}

	corner := -1
	if heading != nil {
		switch position {
		case config.DateTopRight:
			corner = 0
		case config.DateBottomRight:
			corner = height - 1
		case config.DateBorderLeft, config.DateBorderRight:
			label = heading
		}
	}
	rows = make([]term.Line, height)
	for i, line := range lines {
		if i == corner {
			rows[i] = cornerLine(line, heading, width, padding, marked[i])
		} else {
			rows[i] = cellLine(line, width, padding, marked[i])
		}
	}
	return rows, label
}

func cellLine(line term.Line, width, padding int, selected bool) term.Line {
	line = padCell(clipLine(line, width-2*padding), padding)
	if selected {
		highlight(line)
	}
	return line
}

// cornerLine right-aligns the date in a cell row and clips the row's own
// content to the space left of it. A selected entry's highlight stops
// before the date: dates are never painted.
func cornerLine(line, date term.Line, width, padding int, selected bool) term.Line {
	inner := width - 2*padding
	if belgi.Width(date) > inner && len(date) > 1 {
		date = date[:1]
	}
	date = belgi.Fit(date, min(belgi.Width(date), inner))
	room := inner - belgi.Width(date)
	pad := strings.Repeat(" ", padding)
	left := term.Line{{Text: pad}}
	if room > 1 {
		left = append(append(left, clipLine(line, room-1)...), term.Seg{Text: " "})
	} else {
		left = append(left, belgi.Fit(nil, room)...)
	}
	if selected {
		highlight(left)
	}
	return append(append(left, date...), term.Seg{Text: pad})
}

func padCell(line term.Line, padding int) term.Line {
	if padding > 0 {
		pad := term.Seg{Text: strings.Repeat(" ", padding)}
		line = append(append(term.Line{pad}, line...), pad)
	}
	return line
}

// highlight marks a line as selected. It changes the line in place.
func highlight(line term.Line) {
	for i := range line {
		line[i].St.BG = selection
		line[i].St.Dim = false
	}
}

func clipLine(line term.Line, width int) term.Line {
	if width > 0 && belgi.Width(line) > width {
		return append(belgi.Fit(line, width-1), term.Seg{Text: "…"})
	}
	return belgi.Fit(line, width)
}

func (a *app) statusLine() term.Line {
	if a.notice != "" {
		return term.Text(a.notice, a.noticeStyle())
	}
	list := a.itemsFor(a.currentKey())
	a.cursor.Visible(len(list), a.itemRows)
	date := a.day.Format(state.DateFormat)
	if len(list) == 0 {
		return term.Text(" "+date, muted)
	}
	it := list[a.cursor.Index]
	date = itemDate(it)
	line := term.Text(fmt.Sprintf(" %s  %d/%d  ", date, a.cursor.Index+1, len(list)), muted)
	return append(line, itemLine(it, false, true)...)
}

func (a *app) noticeStyle() term.Style {
	if a.failed {
		return danger
	}
	if a.notice != "" {
		return accent
	}
	return muted
}

func itemDate(it state.Item) string {
	if it.Date == "" {
		return "No date"
	}
	return it.Date
}

func itemLine(it state.Item, board, detail bool) term.Line {
	var prefix string
	prefixStyle, titleStyle := muted, term.Plain
	if it.Kind == state.Appointment {
		prefixStyle = accent
		prefix = "@"
		if detail {
			prefix += itemTime(it)
		} else {
			prefix += it.Start
		}
		prefix += " "
	} else {
		switch it.Status {
		case state.Doing:
			prefix, prefixStyle = "> ", warning
		case state.Done:
			prefix, prefixStyle, titleStyle = "x ", positive, muted
		default:
			prefix = "- "
		}
		if board {
			prefix, prefixStyle = itemDate(it)+"  ", muted
		}
	}
	line := term.Text(prefix, prefixStyle)
	if it.Priority != 0 {
		line = append(line, term.Seg{Text: fmt.Sprintf("P%d ", it.Priority), St: warning})
	}
	return append(line, term.Seg{Text: it.Title, St: titleStyle})
}
