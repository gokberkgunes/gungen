package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"

	"gungen/internal/config"
	"gungen/internal/state"
)

func lineText(line term.Line) string {
	var out strings.Builder
	for _, segment := range line {
		out.WriteString(segment.Text)
	}
	return strings.TrimRight(out.String(), " ")
}

func TestViewsDrawDistinctGrids(t *testing.T) {
	a := newApp(nil, []state.Item{
		{ID: 1, Kind: state.Task, Title: "Draft", Date: "2026-12-01", Status: state.Todo},
		{ID: 2, Kind: state.Appointment, Title: "Call", Date: "2026-11-30", Start: "09:00"},
		{ID: 3, Kind: state.Task, Title: "Review", Date: "2026-12-03", Status: state.Doing},
		{ID: 4, Kind: state.Task, Title: "Ship", Status: state.Done},
	})
	date, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	a.goTo(date)

	const width, height = 134, 48
	month := a.draw(width, height)
	if got := lineText(month[0]); !strings.HasSuffix(got, "December 2026") {
		t.Fatalf("month header: %q", got)
	}
	firstWeek := strings.Split(lineText(month[2]), "┬")
	if strings.Contains(firstWeek[0], "0") || !strings.HasPrefix(firstWeek[1], "─ 01 ─") {
		t.Fatalf("December starts under Tuesday: %q", lineText(month[2]))
	}
	if got := strings.Fields(lineText(month[1])); strings.Join(got, " ") != "Monday Tuesday Wednesday Thursday Friday Saturday Sunday" {
		t.Fatalf("weekday order: %q", got)
	}
	if got := strings.Count(lineText(month[11]), "┼"); got != 6 {
		t.Fatalf("month has %d internal dividers between weeks, want 6", got)
	}
	if got := lineText(month[3]); !strings.Contains(got, "- Draft") || strings.Contains(got, "Call") {
		t.Fatalf("first week in month: %q", got)
	}
	if got := lineText(month[height-3]); !strings.HasPrefix(got, "└") {
		t.Fatalf("month grid should extend to the footer: %q", got)
	}

	a.key("tab")
	week := a.draw(width, height)
	if got := lineText(week[0]); !strings.HasSuffix(got, "2026-11-30 – 2026-12-06") {
		t.Fatalf("week header: %q", got)
	}
	if got := lineText(week[3]); !strings.Contains(got, "@09:00 Call") || !strings.Contains(got, "- Draft") {
		t.Fatalf("week should show dates from both months: %q", got)
	}
	if got := lineText(week[height-3]); !strings.HasPrefix(got, "└") || strings.Count(got, "┴") != 6 {
		t.Fatalf("week should fill the view with seven columns: %q", got)
	}

	a.key("tab")
	board := a.draw(width, height)
	if got := lineText(board[0]); !strings.HasSuffix(got, "New tasks · 2026-12-01") {
		t.Fatalf("board header: %q", got)
	}
	for _, heading := range []string{"Todo (1)", "Doing (1)", "Done (1)"} {
		if got := lineText(board[3]); !strings.Contains(got, heading) {
			t.Errorf("board header %q missing from %q", heading, got)
		}
	}
	if got := lineText(board[4]); !strings.Contains(got, "No date  Ship") || strings.Contains(got, "Call") {
		t.Fatalf("board items: %q", got)
	}
}

func TestTabsShowTheCurrentView(t *testing.T) {
	a := newApp(nil, nil)
	labels := [viewCount]string{"1 Month", "2 Week", "3 Kanban", "4 Planner"}
	for current := range labels {
		a.switchView(view(current))
		line := a.draw(minWidth, minHeight)[0]
		for i, label := range labels {
			var found bool
			for _, segment := range line {
				if strings.TrimSpace(segment.Text) == label {
					found = true
					active := segment.St.FG == accent.FG && segment.St.BG == selection
					if active != (i == current) {
						t.Errorf("tab %q has style %+v with %q selected", label, segment.St, labels[current])
					}
					break
				}
			}
			if !found {
				t.Errorf("tab %q missing in %q", label, lineText(line))
			}
		}
	}
}

func TestSmallTerminalKeepsTheMinimumLayout(t *testing.T) {
	a := newApp(nil, nil)
	for view := range viewCount {
		a.switchView(view)
		for _, size := range [][2]int{{0, 0}, {1, 1}, {minWidth - 1, minHeight}, {minWidth, minHeight - 1}} {
			lines := a.draw(size[0], size[1])
			if len(lines) != minHeight || widget.Width(lines[0]) != minWidth {
				t.Errorf("view %d at %dx%d drew %d lines, %d wide", view, size[0], size[1], len(lines), widget.Width(lines[0]))
			}
		}
	}
}

func TestWeekBoundsAndCompactMonth(t *testing.T) {
	a := newApp(nil, nil)
	a.key("2")
	for _, date := range []string{"0001-01-01", "9999-12-31"} {
		day, err := state.ParseDate(date)
		if err != nil {
			t.Fatal(err)
		}
		a.goTo(day)
		lines := a.draw(80, 24)
		if title := lineText(lines[0]); !strings.Contains(title, date) || strings.Contains(title, "10000-") {
			t.Errorf("week at %s has title %q", date, title)
		}
	}
	a.key("1")
	sixWeekMonth, err := state.ParseDate("2026-08-01")
	if err != nil {
		t.Fatal(err)
	}
	a.goTo(sixWeekMonth)
	if got := lineText(a.draw(minWidth, minHeight)[minHeight-3]); !strings.HasPrefix(got, "└") {
		t.Fatalf("compact six-week month should still show its grid: %q", got)
	}
}

func TestOvernightAppointmentLabel(t *testing.T) {
	it := state.Item{Start: "22:00", End: "01:00"}
	if got := itemTime(it); got != "22:00–01:00 (+1d)" {
		t.Fatalf("overnight label: %q", got)
	}
}

func TestTallMonthShowsWrappedTitlesAndMoreItems(t *testing.T) {
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	items := []state.Item{{ID: 1, Kind: state.Task, Title: "Sediment Presentation", Date: "2026-12-01", Status: state.Todo}}
	for id := 2; id <= 20; id++ {
		items = append(items, state.Item{
			ID: uint64(id), Kind: state.Task, Title: fmt.Sprintf("Task %02d", id),
			Date: "2026-12-01", Status: state.Todo,
		})
	}
	a := newApp(nil, items)
	a.goTo(day)
	const w, h = 120, 90
	lines := a.draw(w, h)
	if got := lineText(lines[3]); !strings.Contains(got, "- Sediment") {
		t.Fatalf("first title line: %q", got)
	}
	if got := lineText(lines[4]); !strings.Contains(got, "Presentation") {
		t.Fatalf("wrapped title line: %q", got)
	}
	if a.itemRows < 10 || !strings.Contains(lineText(lines[13]), "Task 10") {
		t.Fatalf("only %d items fit in the first week", a.itemRows)
	}
	if got := widget.Width(lines[h-3]); got != w-1 || !strings.HasPrefix(lineText(lines[h-3]), "└") {
		t.Fatalf("tall month frame ends with width %d on row %d", got, h-3)
	}
	a.key("G")
	lines = a.draw(w, h)
	for _, line := range lines[:h-2] {
		if strings.Contains(lineText(line), "Task 20") {
			return
		}
	}
	t.Fatal("jumping to the last item left it outside the visible grid")
}

func TestCalendarUsesConfiguredWeekStartAndHeight(t *testing.T) {
	a := newApp(nil, nil)
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	a.goTo(day)
	a.cfg.WeekStart = time.Sunday
	a.cfg.MonthCellHeight = 6

	const w, h = 120, 90
	lines := a.draw(w, h)
	if label := strings.TrimSpace(lineText(lines[1])); !strings.HasPrefix(label, "Sunday") {
		t.Fatalf("configured first weekday: %q", label)
	}
	if at := 2 + 5*(6+1); !strings.HasPrefix(lineText(lines[at]), "└") {
		t.Fatalf("configured cell height put the bottom border outside row %d", at)
	}

	a.key("2")
	lines = a.draw(w, h)
	if label := lineText(lines[0]); !strings.HasSuffix(label, "2026-11-29 – 2026-12-05") {
		t.Fatalf("configured Week range: %q", label)
	}
	if !strings.HasPrefix(lineText(lines[h-3]), "└") {
		t.Fatal("the Month height cap also applied to Week")
	}
}

func TestDatePositions(t *testing.T) {
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	items := []state.Item{{ID: 1, Kind: state.Task, Title: "Draft", Date: "2026-12-01", Status: state.Todo}}
	// At 120x28 the first week has rows 3-6, and Tuesday is the second column.
	tuesday := func(line term.Line, divider string) string {
		columns := strings.Split(lineText(line), divider)
		if divider == "│" {
			return columns[2]
		}
		return columns[1]
	}
	for _, test := range []struct {
		position config.DatePosition
		check    func(lines []term.Line) bool
	}{
		{config.DateBorderLeft, func(lines []term.Line) bool {
			return strings.HasPrefix(tuesday(lines[2], "┬"), "─ 01 ─") && tuesday(lines[3], "│") == " - Draft"+strings.Repeat(" ", 8)
		}},
		{config.DateBorderRight, func(lines []term.Line) bool {
			return strings.HasSuffix(tuesday(lines[2], "┬"), "─ 01 ─") && strings.HasPrefix(tuesday(lines[3], "│"), " - Draft")
		}},
		{config.DateLine, func(lines []term.Line) bool {
			return !strings.Contains(lineText(lines[2]), "01") && strings.TrimSpace(tuesday(lines[3], "│")) == "01" &&
				strings.HasPrefix(tuesday(lines[4], "│"), " - Draft")
		}},
		{config.DateTopRight, func(lines []term.Line) bool {
			cell := tuesday(lines[3], "│")
			return strings.HasPrefix(cell, " - Draft") && strings.HasSuffix(cell, " 01 ")
		}},
		{config.DateBottomRight, func(lines []term.Line) bool {
			return strings.HasPrefix(tuesday(lines[3], "│"), " - Draft") && strings.TrimSpace(tuesday(lines[6], "│")) == "01"
		}},
	} {
		a := newApp(nil, items)
		a.cfg.DatePosition = test.position
		a.goTo(day)
		lines := a.draw(120, 28)
		if !test.check(lines) {
			t.Errorf("%s:\n%s\n%s\n%s\n%s\n%s", test.position, lineText(lines[2]),
				lineText(lines[3]), lineText(lines[4]), lineText(lines[5]), lineText(lines[6]))
		}
	}
}

func TestDateColor(t *testing.T) {
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(nil, nil)
	a.cfg.DateColor = term.Idx(3)
	a.goTo(day)
	a.today = day.AddDate(0, 0, 1)
	find := func(line term.Line, text string) term.Style {
		for _, segment := range line {
			if segment.Text == text {
				return segment.St
			}
		}
		t.Fatalf("%q missing from %q", text, lineText(line))
		return term.Style{}
	}
	for _, view := range []string{"1", "2"} {
		a.key(view)
		rule := a.draw(120, 28)[2]
		if got := find(rule, "03"); got.FG != a.cfg.DateColor || !got.Bold || got.Underline {
			t.Errorf("view %s: date style %+v", view, got)
		}
		if got := find(rule, "02"); got.FG != a.cfg.DateColor || !got.Underline {
			t.Errorf("view %s: today should keep its color and be underlined: %+v", view, got)
		}
		if got := find(rule, "01"); got.FG != accent.FG || got.Underline {
			t.Errorf("view %s: selected date style %+v", view, got)
		}
	}
	a.key("4")
	line := a.draw(100, 24)[3]
	if got := find(line, "02"); got.FG != a.cfg.DateColor || !got.Underline {
		t.Errorf("planner: today should keep its color and be underlined: %+v", got)
	}
	if got := find(line, "01"); got.FG != accent.FG || got.Underline {
		t.Errorf("planner: selected date style %+v", got)
	}
}

func TestSelectedDateIsNotPainted(t *testing.T) {
	day, err := state.ParseDate("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	items := []state.Item{{ID: 1, Kind: state.Task, Title: "Draft", Date: "2026-12-01", Status: state.Todo}}
	painted := func(line term.Line) (date, entry bool) {
		for _, segment := range line {
			if segment.St.BG != 0 {
				date = date || segment.Text == "01"
				entry = entry || strings.Contains(segment.Text, "Draft")
			}
		}
		return date, entry
	}
	for _, position := range []config.DatePosition{
		config.DateBorderLeft, config.DateBorderRight, config.DateLine, config.DateTopRight, config.DateBottomRight,
	} {
		a := newApp(nil, items)
		a.cfg.DatePosition = position
		a.goTo(day)
		var dateFound, entryFound bool
		for _, line := range a.draw(120, 28)[2:7] {
			date, entry := painted(line)
			dateFound, entryFound = dateFound || date, entryFound || entry
			if !strings.Contains(lineText(line), "01") {
				continue
			}
			for _, segment := range line {
				if segment.Text == "01" && segment.St.FG != accent.FG {
					t.Errorf("%s: selected date style %+v", position, segment.St)
				}
			}
		}
		if dateFound || !entryFound {
			t.Errorf("%s: date painted %v, selected entry painted %v", position, dateFound, entryFound)
		}
	}

	a := newApp(nil, items)
	a.goTo(day)
	a.key("4")
	for _, line := range a.draw(100, 24)[2:9] {
		if date, _ := painted(line); date {
			t.Errorf("planner paints the selected date: %q", lineText(line))
		}
	}
}
