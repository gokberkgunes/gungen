package ui

import (
	"path/filepath"
	"testing"

	"gungen/internal/config"
	"gungen/internal/state"
)

func TestTaskChangesAndUndo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.json")
	s, items, err := state.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := newApp(s, items)
	a.draw(96, 24)
	a.key("3")
	a.key("a")
	a.paste("Draft | 更新")
	a.key("enter")
	if got := a.selected(); got.Title != "Draft | 更新" || got.Date != a.day.Format(state.DateFormat) {
		t.Fatalf("new task = %#v", got)
	}

	a.key("L")
	if got := a.selected(); got.Status != state.Doing || a.column != 1 {
		t.Fatalf("after status change = %#v in column %d", got, a.column)
	}

	a.key("L")
	if got := a.selected(); got.Status != state.Done || a.column != 2 {
		t.Fatalf("after completion = %#v in column %d", got, a.column)
	}
	a.key("u")
	if got := a.selected(); got.Status != state.Doing || a.column != 1 {
		t.Fatalf("undo failed to restore status: %#v in column %d", got, a.column)
	}

	a.key("x")
	a.key("esc")
	if len(a.items) != 1 {
		t.Fatal("canceling delete removed the task")
	}
	a.key("x")
	a.key("y")
	if len(a.items) != 0 {
		t.Fatal("confirmed delete left the task")
	}
	a.key("u")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, got, err := state.Open(path)
	if err == nil {
		defer reopened.Close()
	}
	if err != nil || len(got) != 1 || got[0].Status != state.Doing {
		t.Fatalf("undo was not saved: %#v, %v", got, err)
	}
}

func TestMonthClampsAtLeapDay(t *testing.T) {
	date, err := state.ParseDate("2024-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if got := shiftMonth(date, 1).Format(state.DateFormat); got != "2024-02-29" {
		t.Fatalf("January 31 plus one month = %s", got)
	}
}

func TestEscapeKeepsUnsavedFormUntilConfirmed(t *testing.T) {
	a := newApp(nil, nil)
	a.key("a")
	a.key("esc")
	if a.form != nil {
		t.Fatal("an untouched form should close on Escape")
	}
	a.key("a")
	a.paste("Working title")
	a.key("esc")
	if a.form == nil || !a.form.discard {
		t.Fatal("Escape did not ask before discarding edits")
	}
	a.key("c")
	if a.form == nil || a.form.discard || string(a.form.fields[0].input.text) != "Working title" {
		t.Fatal("canceling discard did not preserve the original draft")
	}
	a.key("esc")
	if a.key("ctrl-c") || a.form == nil || a.form.discard {
		t.Fatal("a key other than y closed the pending discard")
	}
	a.key("esc")
	a.key("y")
	if a.form != nil {
		t.Fatal("confirming discard should close the form")
	}
}

func TestSaveReportsItemsHiddenByFilter(t *testing.T) {
	s, items, err := state.Open(filepath.Join(t.TempDir(), "items.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := newApp(s, items)
	a.query[a.view] = "other"
	a.key("a")
	a.paste("New task")
	a.key("enter")
	if len(a.items) != 1 || a.selected().ID != 0 || a.notice != "Saved · hidden by the current filter" {
		t.Fatalf("saving under filter gave items %v, selection %v, notice %q", a.items, a.selected(), a.notice)
	}
}

func TestTurkishSearchMatchesDottedAndDotlessI(t *testing.T) {
	it := state.Item{Title: "IŞIK", Notes: "İZMİR"}
	for _, query := range []string{"ışık", "işik", "IŞIK", "İŞİK", "ızmır", "izmir"} {
		if !matches(it, query) {
			t.Errorf("query %q did not match %q or %q", query, it.Title, it.Notes)
		}
	}
	if matches(it, "isik") {
		t.Error("search discarded the distinction between s and ş")
	}
}

func TestRepeatCompletionAndUndo(t *testing.T) {
	s, _, err := state.Open(filepath.Join(t.TempDir(), "items.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := newApp(s, nil)
	it := state.Item{ID: 1, Kind: state.Task, Title: "Review", Status: state.Todo, Date: "2024-01-31", Repeat: "monthly"}
	if !a.edit(it) {
		t.Fatal(a.notice)
	}
	a.follow(it)
	a.key(" ")
	if got := a.selected(); got.Date != "2024-02-29" || got.Status != state.Todo {
		t.Fatalf("next occurrence = %+v", got)
	}
	a.key("u")
	if got := a.selected(); got != it {
		t.Fatalf("undo = %+v", got)
	}
}

func TestEmptyDayEnterBinding(t *testing.T) {
	a := newApp(nil, nil)
	a.key("enter")
	if a.form != nil {
		t.Fatal("empty-day creation enabled by default")
	}
	a.cfg.EnterCreatesTask = true
	a.cfg.Bindings = map[string]string{"N": "enter"}
	a.key("N")
	if a.form == nil || !a.form.add || a.form.base.Date != a.currentKey() {
		t.Fatal("expected a task form for the selected date")
	}
	a.key("N")
	if got := string(a.form.fields[0].input.text); got != "N" {
		t.Fatalf("form input = %q", got)
	}
	a.form = nil
	a.items = []state.Item{{ID: 1, Title: "Hidden", Date: a.currentKey()}}
	a.query[a.view] = "other"
	a.key("N")
	if a.form != nil {
		t.Fatal("created task on filtered occupied day")
	}
}

func TestKeyBindings(t *testing.T) {
	a := newApp(nil, nil)
	a.cfg.Bindings = map[string]string{"J": "tab", "K": "shift-tab", "tab": "J", "q": config.Unbound}
	a.key("J")
	if a.view != week {
		t.Fatalf("J should switch to the next view, got %d", a.view)
	}
	a.key("tab")
	if a.view != week {
		t.Fatalf("tab bound to next-item switched to view %d", a.view)
	}
	a.key("K")
	if a.view != month {
		t.Fatalf("K should switch to the previous view, got %d", a.view)
	}
	if a.key("q") {
		t.Fatal("q bound to none still quits")
	}
	if !a.key("ctrl-c") {
		t.Fatal("ctrl-c should always quit")
	}
}
