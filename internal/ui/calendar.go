package ui

import (
	"cmp"
	"strings"
	"time"
	"unicode"

	"gungen/internal/state"
)

func todayDate() time.Time {
	y, m, d := time.Now().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func validYear(d time.Time) bool {
	return d.Year() >= 1 && d.Year() <= 9999
}

const firstWeekday = time.Monday

func weekdayColumn(day, first time.Weekday) int {
	return (int(day) - int(first) + 7) % 7
}

func weekBeginning(d time.Time, first time.Weekday) time.Time {
	return d.AddDate(0, 0, -weekdayColumn(d.Weekday(), first))
}

func shiftMonth(d time.Time, delta int) time.Time {
	month := time.Date(d.Year(), d.Month()+time.Month(delta), 1, 0, 0, 0, 0, time.UTC)
	last := month.AddDate(0, 1, -1).Day()
	return month.AddDate(0, 0, min(last, d.Day())-1)
}

func itemTime(it state.Item) string {
	if it.Start == "" {
		return "All day"
	}
	if it.End == "" {
		return it.Start
	}
	label := it.Start + "–" + it.End
	if it.End < it.Start {
		label += " (+1d)"
	}
	return label
}

func taskOrder(a, b state.Item) int {
	if n := cmp.Compare(priorityOrder(a.Priority), priorityOrder(b.Priority)); n != 0 {
		return n
	}
	if a.Date != b.Date && (a.Date == "" || b.Date == "") {
		if a.Date == "" {
			return 1
		}
		return -1
	}
	if n := cmp.Compare(a.Date, b.Date); n != 0 {
		return n
	}
	return cmp.Compare(a.ID, b.ID)
}

func priorityOrder(n int) int {
	if n == 0 {
		return 4
	}
	return n
}

func matches(it state.Item, query string) bool {
	if query == "" {
		return true
	}
	query = foldSearch(query)
	return strings.Contains(foldSearch(it.Title), query) ||
		strings.Contains(foldSearch(it.Notes), query)
}

func foldSearch(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case 'I', 'İ', 'ı':
			return 'i'
		default:
			return unicode.ToLower(r)
		}
	}, text)
}

func calendarOrder(a, b state.Item) int {
	if a.Kind != b.Kind {
		return cmp.Compare(a.Kind, b.Kind)
	}
	if a.Kind == state.Appointment {
		if a.Start != b.Start && (a.Start == "" || b.Start == "") {
			if a.Start == "" {
				return 1
			}
			return -1
		}
		if n := cmp.Compare(a.Start, b.Start); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	}
	return taskOrder(a, b)
}
