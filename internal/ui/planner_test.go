package ui

import (
	"strings"
	"testing"
	"time"

	"gungen/internal/state"
)

func TestPlannerShowsMonthAndThreeAgendaSections(t *testing.T) {
	a := newApp(nil, []state.Item{
		{ID: 1, Kind: state.Task, Title: "Send slides", Date: "2026-12-01", Status: state.Todo},
		{ID: 2, Kind: state.Appointment, Title: "Team meeting", Date: "2026-12-01", Start: "09:00", End: "10:00"},
		{ID: 3, Kind: state.Task, Title: "Sort notes", Status: state.Doing},
		{ID: 4, Kind: state.Task, Title: "Finish draft", Date: "2026-12-02", Status: state.Todo},
	})
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	a.goTo(day)
	a.key("4")

	lines := a.draw(100, 24)
	if title := lineText(lines[1]); !strings.Contains(title, "December 2026") || !strings.Contains(title, "┬") {
		t.Fatalf("planner panes: %q", title)
	}
	if !strings.Contains(lineText(lines[2]), "Mo Tu We Th Fr Sa Su") ||
		!strings.Contains(lineText(lines[3]), "01·02·") {
		t.Fatalf("compact calendar has the wrong headings or date markers: %q / %q", lineText(lines[2]), lineText(lines[3]))
	}

	var screen strings.Builder
	for _, line := range lines {
		screen.WriteString(lineText(line) + "\n")
	}
	for _, text := range []string{"Appointments", "@09:00–10:00 Team meeting", "Scheduled tasks",
		"Send slides", "Undated tasks", "Sort notes"} {
		if !strings.Contains(screen.String(), text) {
			t.Errorf("planner is missing %q", text)
		}
	}
	if strings.Contains(screen.String(), "Finish draft") {
		t.Error("another day's item leaked into the agenda")
	}

	a.key("J")
	a.key("J")
	if chosen := a.selected(); chosen.ID != 3 {
		t.Fatalf("J did not reach the undated task: %+v", chosen)
	}
	a.key("enter")
	if a.form == nil || a.form.base.ID != 3 {
		t.Fatal("Enter did not open the selected undated task")
	}
	a.key("esc")
	a.key("l")
	if chosen := a.selected(); chosen.ID != 4 {
		t.Fatalf("day navigation did not update the agenda: %+v", chosen)
	}
	a.key("]")
	if got := a.day.Format(state.DateFormat); got != "2027-01-02" {
		t.Fatalf("month navigation reached %s", got)
	}

	a.key("tab")
	if a.view != month {
		t.Fatal("Tab from Planner should wrap to Month")
	}
	a.key("shift-tab")
	if a.view != planner {
		t.Fatal("Shift-Tab from Month should wrap to Planner")
	}
}

func TestPlannerStacksOnNarrowTerminals(t *testing.T) {
	a := newApp(nil, []state.Item{{ID: 1, Kind: state.Task, Title: "Sort notes", Status: state.Todo}})
	a.cfg.WeekStart = time.Sunday
	a.key("4")
	lines := a.draw(40, 24)
	if line := lineText(lines[1]); strings.Contains(line, "┬") {
		t.Fatalf("narrow planner should use one pane: %q", line)
	}
	if line := lineText(lines[2]); !strings.Contains(line, "Su Mo Tu We Th Fr Sa") {
		t.Fatalf("compact planner ignored the week start: %q", line)
	}

	a.key("G")
	lines = a.draw(40, 8)
	for _, line := range lines[1 : len(lines)-2] {
		if strings.Contains(lineText(line), "Sort notes") {
			return
		}
	}
	t.Fatal("selected agenda item should remain visible at short heights")
}
