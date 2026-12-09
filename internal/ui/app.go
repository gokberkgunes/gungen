package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gokberkgunes/belgi"

	"gungen/internal/config"
	"gungen/internal/state"
)

type view int

const (
	month view = iota
	week
	kanban
	planner
	viewCount
)

var boardStatuses = [...]string{state.Todo, state.Doing, state.Done}

type app struct {
	store     *state.Store
	cfg       config.Config
	items     []state.Item
	undo      []state.Item
	undoID    uint64
	dirtyUndo bool

	day, today time.Time
	view       view
	column     int
	focused    bool
	cursor     belgi.Cursor
	itemRows   int
	query      [viewCount]string

	form       *itemForm
	prompt     *prompt
	remove     state.Item
	help       bool
	helpOffset int
	helpPage   int
	notice     string
	failed     bool
}

func newApp(s *state.Store, items []state.Item) *app {
	now := todayDate()
	return &app{store: s, cfg: config.Default(), items: items, day: now, today: now, focused: true}
}

func (a *app) itemsFor(key string) []state.Item {
	if key == "" {
		return nil
	}
	var list, undated []state.Item
	order := calendarOrder
	if a.view == kanban {
		order = taskOrder
	}
	for _, it := range a.items {
		if a.view == kanban {
			if it.Kind != state.Task || it.Status != key {
				continue
			}
		} else if it.Date != key {
			if a.view == planner && it.Kind == state.Task && it.Date == "" && matches(it, a.query[a.view]) {
				undated = append(undated, it)
			}
			continue
		}
		if matches(it, a.query[a.view]) {
			list = append(list, it)
		}
	}
	slices.SortFunc(list, order)
	slices.SortFunc(undated, taskOrder)
	return append(list, undated...)
}

func (a *app) currentKey() string {
	if a.view == kanban {
		return boardStatuses[a.column]
	}
	return a.day.Format(state.DateFormat)
}

func (a *app) selected() state.Item {
	list := a.itemsFor(a.currentKey())
	if len(list) == 0 {
		return state.Item{}
	}
	return list[min(a.cursor.Index, len(list)-1)]
}

func (a *app) selectID(id uint64) {
	list := a.itemsFor(a.currentKey())
	for i, it := range list {
		if it.ID == id {
			a.cursor.Index = i
			break
		}
	}
	a.cursor.Visible(len(list), a.itemRows)
}

func (a *app) follow(it state.Item) bool {
	if a.view == kanban {
		if it.Kind != state.Task {
			return false
		}
		a.gotoColumn(slices.Index(boardStatuses[:], it.Status))
	} else if it.Date != "" {
		day, _ := state.ParseDate(it.Date)
		a.goTo(day)
	} else if a.view != planner {
		return false
	}
	a.selectID(it.ID)
	return true
}

func (a *app) goTo(day time.Time) {
	if !validYear(day) {
		a.say("Date limit: 0001-01-01 through 9999-12-31")
		return
	}
	if !day.Equal(a.day) {
		a.day = day
		if a.view != kanban {
			a.cursor = belgi.Cursor{}
		}
	}
}

func (a *app) gotoColumn(column int) {
	if column >= 0 && column < len(boardStatuses) && column != a.column {
		a.column = column
		a.cursor = belgi.Cursor{}
	}
}

func (a *app) switchView(next view) {
	if a.view != next {
		a.view = next
		a.cursor = belgi.Cursor{}
	}
}

func (a *app) say(text string) {
	a.notice, a.failed = text, false
}

func (a *app) fail(err error) {
	a.notice, a.failed = err.Error(), true
}

func (a *app) commit(items []state.Item, message string, undo bool) bool {
	warning, err := a.store.Save(items)
	if err != nil {
		a.fail(fmt.Errorf("save: %w", err))
		return false
	}
	selected := a.selected().ID
	if undo {
		a.undo, a.undoID, a.dirtyUndo = a.items, selected, true
	} else {
		a.undo, a.undoID, a.dirtyUndo = nil, 0, false
	}
	a.items = items
	a.selectID(selected)
	a.say(message)
	if warning != "" {
		a.notice, a.failed = warning, true
	}
	return true
}

func (a *app) edit(it state.Item) bool {
	next := slices.Clone(a.items)
	for i, current := range a.items {
		if current.ID == it.ID {
			next[i] = it
			return a.commit(next, "Saved", true)
		}
	}
	next = append(next, it)
	return a.commit(next, titleKind(it.Kind)+" added", true)
}

func (a *app) delete(it state.Item) {
	for i, current := range a.items {
		if current.ID == it.ID {
			next := slices.Delete(slices.Clone(a.items), i, i+1)
			if a.commit(next, titleKind(it.Kind)+" deleted · u undo", true) {
				a.remove = state.Item{}
			}
			return
		}
	}
}

func (a *app) revert() {
	if !a.dirtyUndo {
		a.say("Nothing to undo")
		return
	}
	index := slices.IndexFunc(a.undo, func(it state.Item) bool { return it.ID == a.undoID })
	if index < 0 {
		a.commit(a.undo, "Undone", false)
		return
	}
	it := a.undo[index]
	if a.commit(a.undo, "Undone", false) {
		a.follow(it)
	}
}

func (a *app) newItem(kind string) {
	var last uint64
	for _, it := range a.items {
		last = max(last, it.ID)
	}
	if last == ^uint64(0) {
		a.fail(fmt.Errorf("item IDs exhausted"))
		return
	}
	it := state.Item{ID: last + 1, Kind: kind, Date: a.day.Format(state.DateFormat)}
	if kind == state.Task {
		it.Status = state.Todo
	}
	a.form = makeForm(it, true)
}

func (a *app) key(k string) (quit bool) {
	if k == "ctrl-c" && (a.form == nil || !a.form.discard) {
		return true
	}
	a.say("")
	switch {
	case a.form != nil:
		a.handleForm(k)
	case a.prompt != nil:
		a.handlePrompt(k)
	case a.remove.ID != 0:
		switch k {
		case "y":
			a.delete(a.remove)
		case "n", "esc":
			a.remove = state.Item{}
		}
	case a.help:
		switch k {
		case "esc", "q", "?", "enter":
			a.help = false
		case "j", "down":
			a.helpOffset++
		case "k", "up":
			a.helpOffset--
		case "pgdn":
			a.helpOffset += a.helpPage
		case "pgup":
			a.helpOffset -= a.helpPage
		}
	default:
		if target, ok := a.cfg.Bindings[k]; ok {
			if target == config.Unbound {
				return false
			}
			k = target
		}
		return a.navigate(k)
	}
	return false
}

func (a *app) navigate(k string) (quit bool) {
	switch k {
	case "q":
		return true
	case "tab":
		a.switchView((a.view + 1) % viewCount)
	case "shift-tab":
		a.switchView((a.view + viewCount - 1) % viewCount)
	case "1", "2", "3", "4":
		a.switchView(view(k[0] - '1'))
	case "t":
		a.goTo(a.today)
	case "g", "D":
		a.prompt = &prompt{kind: datePrompt, input: makeEditor(a.day.Format(state.DateFormat))}
	case "a":
		a.newItem(state.Task)
	case "m":
		a.newItem(state.Appointment)
	case "/":
		a.prompt = &prompt{kind: searchPrompt, input: makeEditor(a.query[a.view])}
	case "esc":
		if a.query[a.view] != "" {
			a.query[a.view] = ""
			a.cursor = belgi.Cursor{}
		}
	case "?":
		a.help, a.helpOffset = true, 0
	case "u":
		a.revert()
	case "enter", "e", "x", "H", "L", "s", " ":
		a.itemKey(k)
	case "h", "left":
		a.moveAcross(-1)
	case "l", "right":
		a.moveAcross(1)
	case "[", "]":
		step := 1
		if k == "[" {
			step = -1
		}
		switch a.view {
		case month, planner:
			a.goTo(shiftMonth(a.day, step))
		case week:
			a.goTo(a.day.AddDate(0, 0, 7*step))
		}
	default:
		a.moveVertical(k)
	}
	return false
}

func (a *app) moveAcross(step int) {
	if a.view == kanban {
		a.gotoColumn(a.column + step)
	} else {
		a.goTo(a.day.AddDate(0, 0, step))
	}
}

func (a *app) moveVertical(k string) {
	switch k {
	case "J":
		k = "j"
	case "K":
		k = "k"
	default:
		if a.view == month || a.view == planner {
			switch k {
			case "j", "down":
				a.goTo(a.day.AddDate(0, 0, 7))
				return
			case "k", "up":
				a.goTo(a.day.AddDate(0, 0, -7))
				return
			}
		}
	}
	a.cursor.Move(k, len(a.itemsFor(a.currentKey())), a.itemRows)
}

func (a *app) itemKey(k string) {
	it := a.selected()
	if it.ID == 0 {
		if k == "enter" && a.cfg.EnterCreatesTask && a.view != kanban {
			for _, item := range a.items {
				if item.Date == a.currentKey() {
					return
				}
			}
			a.newItem(state.Task)
		}
		return
	}
	switch k {
	case "enter", "e":
		a.form = makeForm(it, false)
	case "x":
		a.remove = it
	default:
		if it.Kind == state.Task {
			a.changeStatus(it, k)
		}
	}
}

func (a *app) changeStatus(it state.Item, k string) {
	current := slices.Index(boardStatuses[:], it.Status)
	next := current
	switch k {
	case "H":
		next--
	case "L":
		next++
	case "s":
		next = (next + 1) % len(boardStatuses)
	case " ":
		next = len(boardStatuses) - 1
		if it.Status == state.Done {
			next = 0
		}
	}
	if next < 0 || next >= len(boardStatuses) {
		return
	}
	it.Status = boardStatuses[next]
	if it.Status == state.Done && it.Repeat != "" {
		date, err := state.ParseDate(it.Date)
		if err != nil {
			a.fail(err)
			return
		}
		switch it.Repeat {
		case "daily":
			date = date.AddDate(0, 0, 1)
		case "weekly":
			date = date.AddDate(0, 0, 7)
		case "monthly":
			date = shiftMonth(date, 1)
		case "yearly":
			date = shiftMonth(date, 12)
		}
		if !validYear(date) {
			a.fail(fmt.Errorf("next due date exceeds year 9999"))
			return
		}
		it.Date, it.Status = date.Format(state.DateFormat), state.Todo
	}
	if a.edit(it) {
		a.follow(it)
	}
}

func titleKind(kind string) string {
	if kind == state.Appointment {
		return "Appointment"
	}
	return "Task"
}

func (a *app) handlePrompt(k string) {
	switch k {
	case "esc":
		a.prompt = nil
	case "enter":
		value := strings.TrimSpace(string(a.prompt.input.text))
		if a.prompt.kind == datePrompt {
			date, err := state.ParseDate(value)
			if err != nil {
				a.fail(err)
				return
			}
			a.goTo(date)
		} else {
			a.query[a.view] = value
			a.cursor = belgi.Cursor{}
		}
		a.prompt = nil
	default:
		a.prompt.input.key(k)
	}
}
