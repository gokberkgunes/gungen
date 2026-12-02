package state

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	Task        = "task"
	Appointment = "appointment"
	Todo        = "todo"
	Doing       = "doing"
	Done        = "done"
)

// Item is a persisted task or appointment.
type Item struct {
	ID       uint64 `json:"id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Date     string `json:"date,omitempty"`
	Start    string `json:"start,omitempty"`
	End      string `json:"end,omitempty"`
	Status   string `json:"status,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Repeat   string `json:"repeat,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

// Validate checks that the fields match the item kind and date format.
func (it Item) Validate() error {
	if it.ID == 0 {
		return fmt.Errorf("missing item ID")
	}
	if strings.TrimSpace(it.Title) == "" || !printable(it.Title) {
		return fmt.Errorf("enter a title with printable text")
	}
	if !printable(it.Notes) {
		return fmt.Errorf("notes must contain printable text")
	}
	if it.Date != "" {
		if _, err := ParseDate(it.Date); err != nil {
			return err
		}
	}
	if it.Repeat != "" {
		if it.Kind != Task || it.Date == "" {
			return fmt.Errorf("repeating tasks need a due date")
		}
		switch it.Repeat {
		case "daily", "weekly", "monthly", "yearly":
		default:
			return fmt.Errorf("repeat must be blank, daily, weekly, monthly, or yearly")
		}
	}
	switch it.Kind {
	case Task:
		if it.Status != Todo && it.Status != Doing && it.Status != Done {
			return fmt.Errorf("invalid task status %q", it.Status)
		}
		if it.Priority < 0 || it.Priority > 3 {
			return fmt.Errorf("priority must be blank or 1–3")
		}
		if it.Start != "" || it.End != "" {
			return fmt.Errorf("tasks cannot have appointment times")
		}
	case Appointment:
		if it.Date == "" {
			return fmt.Errorf("appointments need a date")
		}
		if it.Status != "" || it.Priority != 0 {
			return fmt.Errorf("appointments cannot have a task status or priority")
		}
		for _, value := range []string{it.Start, it.End} {
			if value == "" {
				continue
			}
			t, err := time.Parse("15:04", value)
			if err != nil || t.Format("15:04") != value {
				return fmt.Errorf("use HH:MM for times, or leave them blank for an all-day appointment")
			}
		}
		if it.End != "" {
			if it.Start == "" {
				return fmt.Errorf("enter a start time or clear the end time")
			}
			if it.End == it.Start {
				return fmt.Errorf("end time must differ from start time")
			}
		}
	default:
		return fmt.Errorf("unknown item kind %q", it.Kind)
	}
	return nil
}

func printable(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0
}

// DateFormat is the layout used for persisted dates.
const DateFormat = "2006-01-02"

// ParseDate parses a date in DateFormat.
func ParseDate(s string) (time.Time, error) {
	t, err := time.Parse(DateFormat, s)
	if err != nil || t.Year() < 1 || t.Format(DateFormat) != s {
		return time.Time{}, fmt.Errorf("enter a valid date in YYYY-MM-DD format")
	}
	return t, nil
}
