// Package config loads gungen's settings and key bindings.
package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gokberkgunes/belgi/term"

	"gungen/doc"
)

// DatePosition is where Month and Week cells show their day number.
type DatePosition string

const (
	DateBorderLeft  DatePosition = "border-left"  // On the cell's top border, at the left.
	DateBorderRight DatePosition = "border-right" // On the cell's top border, at the right.
	DateLine        DatePosition = "line"         // On its own line above the entries.
	DateTopRight    DatePosition = "top-right"    // Inside the cell, beside the first entry.
	DateBottomRight DatePosition = "bottom-right" // Inside the cell, beside the last row.
)

var datePositions = []DatePosition{DateBorderLeft, DateBorderRight, DateLine, DateTopRight, DateBottomRight}

// Config controls the week order, Month view height, how dates appear and
// the key bindings.
type Config struct {
	Bindings         map[string]string // Keys to the default keys of their actions.
	EnterCreatesTask bool
	WeekStart        time.Weekday
	MonthCellHeight  int // Zero uses the available terminal height.
	DatePosition     DatePosition
	DateColor        term.Color // Zero uses the terminal's text color.
}

func Default() Config {
	return Config{
		Bindings:     defaultBindings(),
		WeekStart:    time.Monday,
		DatePosition: DateBorderLeft,
		DateColor:    term.Idx(5),
	}
}

// defaultBindings maps every default key to the key its action's views
// handle, such as left to h.
func defaultBindings() map[string]string {
	bindings := make(map[string]string)
	for _, a := range actions {
		for _, key := range a.keys {
			bindings[keyText(key)] = keyText(a.keys[0])
		}
	}
	return bindings
}

// Load reads gungen.conf and input.conf from the application's XDG config
// directory. It first creates the directory and writes either file from its
// sample when missing. An existing file is never changed.
func Load() (Config, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("locate gungen config: %w", err)
	}
	dir = filepath.Join(dir, "gungen")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Config{}, err
	}
	c := Default()
	for _, file := range []struct {
		name   string
		sample []byte
		parse  func(*Config, io.Reader) error
	}{
		{"gungen.conf", doc.Settings, parseSettings},
		{"input.conf", doc.Input, parseInput},
	} {
		path := filepath.Join(dir, file.name)
		if err := create(path, file.sample); err != nil {
			return Config{}, err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return Config{}, err
		}
		if err := file.parse(&c, bytes.NewReader(text)); err != nil {
			return Config{}, fmt.Errorf("%s: %w", path, err)
		}
	}
	return c, nil
}

// create writes a missing config file from its sample.
func create(path string, sample []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = file.Write(sample)
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(path)
	}
	return err
}

func eachLine(r io.Reader, read func(n int, line string) error) error {
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		if err := read(n, scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// parseSettings reads gungen.conf, where each line is "setting = value".
func parseSettings(c *Config, r io.Reader) error {
	return eachLine(r, func(n int, line string) error {
		line = uncomment(line)
		if strings.TrimSpace(line) == "" {
			return nil
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("line %d: expected key = value", n)
		}
		key = strings.TrimSpace(key)
		value = strings.ToLower(strings.TrimSpace(value))
		switch key {
		case "enter_creates_task":
			switch value {
			case "true", "false":
				c.EnterCreatesTask = value == "true"
			default:
				return fmt.Errorf("line %d: enter_creates_task must be true or false", n)
			}
		case "week_start":
			switch value {
			case "monday":
				c.WeekStart = time.Monday
			case "sunday":
				c.WeekStart = time.Sunday
			default:
				return fmt.Errorf("line %d: week_start must be monday or sunday", n)
			}
		case "month_cell_height":
			if value == "auto" {
				c.MonthCellHeight = 0
				return nil
			}
			height, err := strconv.Atoi(value)
			if err != nil || height < 1 {
				return fmt.Errorf("line %d: month_cell_height must be auto or a positive integer", n)
			}
			c.MonthCellHeight = height
		case "date_position":
			if !slices.Contains(datePositions, DatePosition(value)) {
				return fmt.Errorf("line %d: date_position must be one of %s", n, positionList())
			}
			c.DatePosition = DatePosition(value)
		case "date_color":
			color, ok := parseColor(value)
			if !ok {
				return fmt.Errorf("line %d: date_color must be a color name, 0-255, #rrggbb or default", n)
			}
			c.DateColor = color
		default:
			if strings.HasPrefix(key, "bind.") {
				return fmt.Errorf("line %d: key bindings belong in input.conf", n)
			}
			return fmt.Errorf("line %d: unknown setting %q", n, key)
		}
		return nil
	})
}

// An action is something a key can do in the main views. Its keys are the
// defaults; gungen's views handle the first of them.
type action struct {
	name string
	keys []string
}

// actions lists every action with its default keys, in the order of the
// sample input.conf.
var actions = []action{
	{"move-left", []string{"h", "left"}},
	{"move-right", []string{"l", "right"}},
	{"move-down", []string{"j", "down"}},
	{"move-up", []string{"k", "up"}},
	{"next-item", []string{"J"}},
	{"previous-item", []string{"K"}},
	{"first-item", []string{"home"}},
	{"last-item", []string{"G", "end"}},
	{"page-down", []string{"pgdn", "ctrl-d"}},
	{"page-up", []string{"pgup", "ctrl-u"}},
	{"next-period", []string{"]"}},
	{"previous-period", []string{"["}},
	{"today", []string{"t"}},
	{"go-to-date", []string{"g", "D"}},
	{"next-view", []string{"tab"}},
	{"previous-view", []string{"shift-tab"}},
	{"month-view", []string{"1"}},
	{"week-view", []string{"2"}},
	{"kanban-view", []string{"3"}},
	{"planner-view", []string{"4"}},
	{"add-task", []string{"a"}},
	{"add-appointment", []string{"m"}},
	{"open", []string{"enter"}},
	{"edit", []string{"e"}},
	{"delete", []string{"x"}},
	{"toggle-done", []string{"space"}},
	{"cycle-status", []string{"s"}},
	{"status-back", []string{"H"}},
	{"status-forward", []string{"L"}},
	{"undo", []string{"u"}},
	{"filter", []string{"/"}},
	{"clear-filter", []string{"esc"}},
	{"help", []string{"?"}},
	{"quit", []string{"q"}},
}

// Unbound is the binding of a key that does nothing.
const Unbound = ""

// parseInput reads input.conf, where each line is "key action". A binding
// replaces the key's default action; the action none makes it do nothing.
// Keys the file leaves out keep their defaults.
func parseInput(c *Config, r io.Reader) error {
	lines := make(map[string]int)
	return eachLine(r, func(n int, line string) error {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			return nil
		}
		if len(fields) < 2 || len(fields) > 2 && !strings.HasPrefix(fields[2], "#") {
			return fmt.Errorf("line %d: expected a key and an action", n)
		}
		key, name := fields[0], fields[1]
		if !bindKey(key) {
			return fmt.Errorf("line %d: unknown key %q", n, key)
		}
		if first, ok := lines[key]; ok {
			return fmt.Errorf("line %d: %s is already bound on line %d", n, key, first)
		}
		lines[key] = n
		target := Unbound
		if name != "none" {
			i := slices.IndexFunc(actions, func(a action) bool { return a.name == name })
			if i < 0 {
				return fmt.Errorf("line %d: unknown action %q", n, name)
			}
			target = keyText(actions[i].keys[0])
		}
		c.Bindings[keyText(key)] = target
		return nil
	})
}

// uncomment drops a comment, which starts at #. A value may itself begin
// with #, as in a #rrggbb color.
func uncomment(line string) string {
	key, value, ok := strings.Cut(line, "=")
	if !ok || strings.Contains(key, "#") {
		line, _, _ = strings.Cut(line, "#")
		return line
	}
	if color, ok := strings.CutPrefix(strings.TrimLeftFunc(value, unicode.IsSpace), "#"); ok {
		color, _, _ = strings.Cut(color, "#")
		return key + "=#" + color
	}
	value, _, _ = strings.Cut(value, "#")
	return key + "=" + value
}

func positionList() string {
	names := make([]string, len(datePositions))
	for i, position := range datePositions {
		names[i] = string(position)
	}
	return strings.Join(names, ", ")
}

var colorNames = strings.Fields("black red green yellow blue magenta cyan white")

// parseColor reads a terminal color name, a "bright-" name, a 256-color
// index, #rrggbb, or default for the terminal's own text color.
func parseColor(value string) (term.Color, bool) {
	switch value {
	case "default":
		return 0, true
	case "gray", "grey":
		value = "bright-black"
	}
	if strings.HasPrefix(value, "#") {
		color := term.Hex(value)
		return color, color != 0
	}
	if index, err := strconv.Atoi(value); err == nil {
		return term.Idx(index), index >= 0 && index <= 255
	}
	name, bright := strings.CutPrefix(value, "bright-")
	index := slices.Index(colorNames, name)
	if index < 0 {
		return 0, false
	}
	if bright {
		index += 8
	}
	return term.Idx(index), true
}

// bindKey reports whether key names a key gungen can receive and rebind.
// Ctrl-C and Ctrl-Z always quit and suspend. The terminal sends Ctrl-H,
// Ctrl-I, Ctrl-J and Ctrl-M as backspace, tab and enter.
func bindKey(key string) bool {
	if letter, ok := strings.CutPrefix(key, "ctrl-"); ok {
		return len(letter) == 1 && letter[0] >= 'a' && letter[0] <= 'z' && !strings.Contains("chijmz", letter)
	}
	return utf8.ValidString(key) && utf8.RuneCountInString(key) == 1 ||
		slices.Contains(strings.Fields("space enter esc tab shift-tab backspace delete up down left right home end pgup pgdn"), key)
}

func keyText(key string) string {
	if key == "space" {
		return " "
	}
	return key
}
