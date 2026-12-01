package ui

import (
	"strings"

	"github.com/gokberkgunes/belgi"
	"github.com/gokberkgunes/belgi/term"
)

func (e editor) draw(width int) term.Line {
	if width <= 0 {
		return nil
	}
	if width == 1 {
		return term.Text(" ", term.Style{BG: selection})
	}
	start, used := e.at, 0
	for start > 0 {
		w := term.RuneWidth(e.text[start-1])
		if used+w > width-2 {
			break
		}
		used += w
		start--
	}
	left := string(e.text[start:e.at])
	cursor, right := " ", ""
	if e.at < len(e.text) {
		cursor = string(e.text[e.at])
		right = string(e.text[e.at+1:])
		if term.Width(cursor) == 0 {
			cursor = " " + cursor
		}
	}
	return belgi.Fit(term.Line{
		{Text: left},
		{Text: cursor, St: term.Style{BG: selection, Bold: true}},
		{Text: right},
	}, width)
}

func (a *app) drawForm(width, height int) ([]term.Line, string) {
	f := a.form
	action := "Edit "
	if f.add {
		action = "Add "
	}
	title := term.Text(action+f.base.Kind, strong)
	rows := height - 2
	visible := min(len(f.fields), rows)
	start := min(max(f.offset, f.field-visible+1), f.field, len(f.fields)-visible)
	f.offset = start
	inner := width - 2
	labelWidth := min(12, max(1, inner/3))
	var body []term.Line
	for i := start; i < start+visible; i++ {
		field := f.fields[i]
		style := muted
		if i == f.field {
			style = accent
		}
		line := belgi.Fit(term.Text(" "+field.label, style), labelWidth)
		if i == f.field {
			line = append(line, field.input.draw(inner-labelWidth)...)
		} else {
			line = append(line, term.Seg{Text: string(field.input.text)})
		}
		body = append(body, line)
	}
	var detail string
	switch f.fields[f.field].label {
	case "Date":
		detail = "YYYY-MM-DD"
	case "Due date":
		detail = "YYYY-MM-DD, or leave blank for No date"
	case "Start":
		detail = "HH:MM, or blank for an all-day appointment"
	case "End":
		detail = "Optional HH:MM. Earlier times end the next day"
	case "Priority":
		detail = "1 is highest · blank for no priority"
	}
	if detail != "" && rows > len(body) {
		if rows > len(body)+1 {
			body = append(body, nil)
		}
		body = append(body, term.Text(" "+detail, muted))
	}
	hints := "Tab fields · Enter save · Esc cancel"
	if f.discard {
		hints = "Discard changes? y discard · any other key keeps editing"
	}
	return belgi.Frame(width, height, 0, title, body, nil, border), hints
}

func (a *app) drawPrompt(width, height int) ([]term.Line, string) {
	title, help := "Filter this view", "Matches titles and notes"
	if a.prompt.kind == datePrompt {
		title, help = "Go to date", "YYYY-MM-DD"
	}
	line := append(term.Line{{Text: " › ", St: accent}}, a.prompt.input.draw(width-5)...)
	body := []term.Line{line, term.Text(" "+help, muted)}
	return belgi.Frame(width, height, 0, term.Text(title, strong), body, nil, border), "Enter apply · Esc cancel"
}

var bindings = []struct{ key, action string }{
	{"1 / 2 / 3 / 4", "Month / Week / Kanban / Planner"},
	{"Tab / Shift-Tab", "Next / previous view"},
	{"h/l or ←/→", "Move a day in calendar views, or a column in Kanban"},
	{"j/k or ↓/↑", "Move a week in Month/Planner, or an item in Week/Kanban"},
	{"J / K", "Next / previous item on the selected date or column"},
	{"G / End", "Last item"},
	{"PgUp / PgDn", "Scroll items by half a page"},
	{"[ / ]", "Previous / next month or week"},
	{"t / g / D", "Today / jump to a date (g or D)"},
	{"/ / Esc", "Filter this view by title or notes / clear filter"},
	{"a / m", "Add a task / appointment on the selected date"},
	{"Enter / e", "Edit the selected item"},
	{"H / L", "Move a task back / forward one status"},
	{"Space / s", "Toggle completion / cycle task status"},
	{"x / u", "Delete with confirmation / undo the last change"},
	{"Ctrl-Z", "Suspend (fg to resume)"},
	{"q / Ctrl-C", "Quit"},
}

func (a *app) drawHelp(width, height int) []term.Line {
	inner := height - 2
	a.helpPage = inner
	a.helpOffset = min(max(a.helpOffset, 0), max(len(bindings)-inner, 0))
	var body []term.Line
	for _, b := range bindings[a.helpOffset:min(a.helpOffset+inner, len(bindings))] {
		left := " " + b.key
		label := min(18, max(8, width/3))
		pad := strings.Repeat(" ", max(label-term.Width(left), 1))
		body = append(body, term.Line{{Text: left + pad, St: accent}, {Text: b.action}})
	}
	return belgi.Frame(width, height, 0, term.Text("Keys", strong), body, nil, border)
}
