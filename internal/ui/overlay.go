package ui

import (
	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"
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
	return widget.Fit(term.Line{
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
		line := widget.Fit(term.Text(" "+field.label, style), labelWidth)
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
	return widget.Frame(width, height, 0, title, body, nil, border), hints
}

func (a *app) drawPrompt(width, height int) ([]term.Line, string) {
	title, help := "Filter this view", "Matches titles and notes"
	if a.prompt.kind == datePrompt {
		title, help = "Go to date", "YYYY-MM-DD"
	}
	line := append(term.Line{{Text: " › ", St: accent}}, a.prompt.input.draw(width-5)...)
	body := []term.Line{line, term.Text(" "+help, muted)}
	return widget.Frame(width, height, 0, term.Text(title, strong), body, nil, border), "Enter apply · Esc cancel"
}
