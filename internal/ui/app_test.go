package ui

import (
	"path/filepath"
	"testing"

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
