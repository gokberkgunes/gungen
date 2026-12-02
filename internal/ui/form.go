package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gungen/internal/state"
)

type editor struct {
	text []rune
	at   int
}

func makeEditor(text string) editor {
	r := []rune(text)
	return editor{text: r, at: len(r)}
}

func (e *editor) key(k string) {
	switch k {
	case "left":
		e.at = max(e.at-1, 0)
	case "right":
		e.at = min(e.at+1, len(e.text))
	case "home", "ctrl-a":
		e.at = 0
	case "end", "ctrl-e":
		e.at = len(e.text)
	case "backspace":
		if e.at > 0 {
			e.text = slices.Delete(e.text, e.at-1, e.at)
			e.at--
		}
	case "delete":
		if e.at < len(e.text) {
			e.text = slices.Delete(e.text, e.at, e.at+1)
		}
	case "ctrl-u":
		e.text, e.at = nil, 0
	default:
		r, size := utf8.DecodeRuneInString(k)
		if size > 0 && size == len(k) && !unicode.IsControl(r) {
			e.insert([]rune{r})
		}
	}
}

func (e *editor) insert(r []rune) {
	const maxInput = 4096
	n := min(len(r), max(maxInput-len(e.text), 0))
	e.text = slices.Insert(e.text, e.at, r[:n]...)
	e.at += n
}

func (a *app) paste(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	r := []rune(strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text))
	if a.form != nil && !a.form.discard {
		a.form.fields[a.form.field].input.insert(r)
	} else if a.prompt != nil {
		a.prompt.input.insert(r)
	}
}

type promptKind int

const (
	datePrompt promptKind = iota
	searchPrompt
)

type prompt struct {
	kind  promptKind
	input editor
}

type formField struct {
	label   string
	initial string
	input   editor
}

type itemForm struct {
	base    state.Item
	add     bool
	fields  []formField
	field   int
	offset  int
	discard bool
}

func makeForm(it state.Item, add bool) *itemForm {
	f := &itemForm{base: it, add: add}
	f.append("Title", it.Title)
	if it.Kind == state.Task {
		f.append("Due date", it.Date)
		priority := ""
		if it.Priority != 0 {
			priority = strconv.Itoa(it.Priority)
		}
		f.append("Priority", priority)
		f.append("Repeat", it.Repeat)
	} else {
		f.append("Date", it.Date)
		f.append("Start", it.Start)
		f.append("End", it.End)
	}
	f.append("Notes", it.Notes)
	return f
}

func (f *itemForm) append(label, value string) {
	f.fields = append(f.fields, formField{label: label, initial: value, input: makeEditor(value)})
}

func (f *itemForm) changed() bool {
	return slices.ContainsFunc(f.fields, func(field formField) bool {
		return field.initial != string(field.input.text)
	})
}

func (f *itemForm) values() (state.Item, error) {
	it := f.base
	value := func(i int) string { return strings.TrimSpace(string(f.fields[i].input.text)) }
	it.Title, it.Date = value(0), value(1)
	if it.Kind == state.Task {
		it.Repeat = strings.ToLower(value(3))
		it.Priority = 0
		if p := value(2); p != "" {
			if len(p) != 1 || p[0] < '1' || p[0] > '3' {
				return it, fmt.Errorf("priority must be blank or 1–3")
			}
			it.Priority = int(p[0] - '0')
		}
	} else {
		it.Start, it.End = value(2), value(3)
	}
	it.Notes = value(len(f.fields) - 1)
	return it, it.Validate()
}

func (a *app) handleForm(k string) {
	f := a.form
	if f.discard {
		f.discard = false
		if k == "y" {
			a.form = nil
		}
		return
	}
	switch k {
	case "esc":
		if f.changed() {
			f.discard = true
		} else {
			a.form = nil
		}
	case "tab", "down":
		f.field = (f.field + 1) % len(f.fields)
	case "shift-tab", "up":
		f.field = (f.field + len(f.fields) - 1) % len(f.fields)
	case "enter":
		it, err := f.values()
		if err != nil {
			a.fail(err)
			return
		}
		if !a.edit(it) {
			return
		}
		visible := a.follow(it)
		if !a.failed {
			switch {
			case visible && !matches(it, a.query[a.view]):
				a.say("Saved · hidden by the current filter")
			case !visible && it.Kind == state.Appointment:
				a.say("Appointment saved · view it in Month or Week")
			case !visible:
				a.say("Undated task saved · view it in Kanban")
			}
		}
		a.form = nil
	default:
		f.fields[f.field].input.key(k)
	}
}
