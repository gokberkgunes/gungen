package ui

import (
	"strings"
	"unicode"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"
)

// wrapMonthEntry allows long titles a second line aligned under their
// first. A compact column leaves the entry on a single, clipped line.
func wrapMonthEntry(line term.Line, width int) []term.Line {
	if widget.Width(line) <= width {
		return []term.Line{line}
	}
	prefix, title := line[:len(line)-1], line[len(line)-1]
	indent := widget.Width(prefix)
	room := width - indent
	if room < 4 {
		return []term.Line{line}
	}

	title.Text = term.Clean(title.Text)
	head := term.Cut(title.Text, room)
	tail := title.Text[len(head):]
	if strings.TrimLeftFunc(tail, unicode.IsSpace) == tail {
		if split := strings.LastIndexFunc(head, unicode.IsSpace); split > 0 {
			head, tail = head[:split], title.Text[split:]
		}
	}
	first, second := title, title
	first.Text = strings.TrimRightFunc(head, unicode.IsSpace)
	second.Text = strings.TrimLeftFunc(tail, unicode.IsSpace)
	return []term.Line{
		append(append(term.Line(nil), prefix...), first),
		{{Text: strings.Repeat(" ", indent)}, second},
	}
}

// cellWindow accounts for wrapped entries while keeping the selected item
// visible. Each entry in the window fits in the available rows.
func cellWindow(cursor *widget.Cursor, entries [][]term.Line, rows int) (start, end int) {
	start, _ = cursor.Visible(len(entries), rows)
	if rows == 0 {
		return start, start
	}

	used := 0
	for i := start; i <= cursor.Index && i < len(entries); i++ {
		used += len(entries[i])
	}
	for used > rows {
		used -= len(entries[start])
		start++
	}
	cursor.Offset = start

	end = start
	for end < len(entries) && len(entries[end]) <= rows {
		rows -= len(entries[end])
		end++
	}
	return start, end
}
