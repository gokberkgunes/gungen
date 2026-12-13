package ui

import (
	"strings"
	"time"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"

	"gungen/internal/state"
)

func (a *app) drawPlanner(width, height int) []term.Line {
	const calendarWidth = 25
	title := term.Text(a.day.Format("January 2006"), strong)
	agenda := a.plannerAgenda(width-calendarWidth-3, height-2)
	return widget.Frame(width, height, calendarWidth, title, a.compactCalendar(calendarWidth), agenda, border)
}

func (a *app) compactCalendar(width int) []term.Line {
	columns, keys := a.cells()
	const cellWidth = 3
	padding := strings.Repeat(" ", (width-columns*cellWidth)/2)
	headings := term.Line{{Text: padding}}
	for i := range columns {
		day := time.Weekday((int(a.cfg.WeekStart) + i) % columns)
		style := muted
		if day == a.day.Weekday() {
			style = accent
		}
		headings = append(headings, term.Seg{Text: day.String()[:2] + " ", St: style})
	}

	marked := make(map[string]bool)
	for _, item := range a.items {
		if item.Date != "" && matches(item, a.query[planner]) {
			marked[item.Date] = true
		}
	}
	today, selected := a.today.Format(state.DateFormat), a.currentKey()
	lines := []term.Line{headings}
	for start := 0; start < len(keys); start += columns {
		line := term.Line{{Text: padding}}
		for _, date := range keys[start : start+columns] {
			if date == "" {
				line = append(line, term.Seg{Text: "   "})
				continue
			}

			style := term.Style{FG: a.cfg.DateColor}
			if date == selected {
				style = accent
			}
			style.Underline = date == today
			marker := " "
			if marked[date] {
				marker = "·"
			}
			line = append(line, term.Seg{Text: date[8:], St: style}, term.Seg{Text: marker, St: warning})
		}
		lines = append(lines, line)
	}
	return lines
}

func agendaSection(item state.Item) int {
	if item.Kind == state.Appointment {
		return 0
	}
	if item.Date != "" {
		return 1
	}
	return 2
}

func (a *app) plannerAgenda(width, height int) []term.Line {
	date := a.day.Format("Monday, Jan 2")
	heading := term.Text(" "+date, accent)

	items := a.itemsFor(a.currentKey())
	a.itemRows = max(height-4, 1)
	a.cursor.Visible(len(items), a.itemRows)

	labels := [...]string{"Appointments", "Scheduled tasks", "Undated tasks"}
	var counts [len(labels)]int
	for _, item := range items {
		counts[agendaSection(item)]++
	}

	var body []term.Line
	var selected int
	itemIndex := 0
	for i, label := range labels {
		body = append(body, clipLine(term.Text(" "+label, strong), width))
		if counts[i] == 0 {
			body = append(body, clipLine(term.Text("   None", muted), width))
			continue
		}
		for _, item := range items[itemIndex : itemIndex+counts[i]] {
			isSelected := itemIndex == a.cursor.Index
			if isSelected {
				selected = len(body)
			}
			line := append(term.Line{{Text: "   "}}, itemLine(item, false, true)...)
			body = append(body, cellLine(line, width, 0, isSelected && a.focused))
			itemIndex++
		}
	}
	scroll := widget.Cursor{Index: selected}
	start, end := scroll.Visible(len(body), height-1)
	return append([]term.Line{clipLine(heading, width)}, body[start:end]...)
}
