// Package config loads gungen's calendar settings.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gokberkgunes/belgi/term"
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

// Config controls the week order, Month view height and how dates appear.
type Config struct {
	Bindings         map[string]string
	EnterCreatesTask bool
	WeekStart        time.Weekday
	MonthCellHeight  int // Zero uses the available terminal height.
	DatePosition     DatePosition
	DateColor        term.Color // Zero uses the terminal's text color.
}

func Default() Config {
	return Config{WeekStart: time.Monday, DatePosition: DateBorderLeft, DateColor: term.Idx(5)}
}

// Load makes the application's XDG config directory and reads its optional
// config file. Without a file, the built-in defaults apply.
func Load() (Config, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("locate gungen config: %w", err)
	}
	dir = filepath.Join(dir, "gungen")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Config{}, err
	}
	path := filepath.Join(dir, "config")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, err
	}
	defer file.Close()
	c, err := parse(file)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func parse(r io.Reader) (Config, error) {
	c := Default()
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := uncomment(scanner.Text())
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("line %d: expected key = value", n)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if physical, ok := strings.CutPrefix(key, "bind."); ok {
			if !bindKey(physical) || !bindKey(value) || physical == "ctrl-c" || physical == "ctrl-z" {
				return Config{}, fmt.Errorf("line %d: invalid key binding", n)
			}
			if c.Bindings == nil {
				c.Bindings = make(map[string]string)
			}
			c.Bindings[keyText(physical)] = keyText(value)
			continue
		}
		value = strings.ToLower(value)
		switch strings.TrimSpace(key) {
		case "enter_creates_task":
			switch value {
			case "true", "false":
				c.EnterCreatesTask = value == "true"
			default:
				return Config{}, fmt.Errorf("line %d: enter_creates_task must be true or false", n)
			}
		case "week_start":
			switch value {
			case "monday":
				c.WeekStart = time.Monday
			case "sunday":
				c.WeekStart = time.Sunday
			default:
				return Config{}, fmt.Errorf("line %d: week_start must be monday or sunday", n)
			}
		case "month_cell_height":
			if value == "auto" {
				c.MonthCellHeight = 0
				continue
			}
			height, err := strconv.Atoi(value)
			if err != nil || height < 1 {
				return Config{}, fmt.Errorf("line %d: month_cell_height must be auto or a positive integer", n)
			}
			c.MonthCellHeight = height
		case "date_position":
			if !slices.Contains(datePositions, DatePosition(value)) {
				return Config{}, fmt.Errorf("line %d: date_position must be one of %s", n, positionList())
			}
			c.DatePosition = DatePosition(value)
		case "date_color":
			color, ok := parseColor(value)
			if !ok {
				return Config{}, fmt.Errorf("line %d: date_color must be a color name, 0-255, #rrggbb or default", n)
			}
			c.DateColor = color
		default:
			return Config{}, fmt.Errorf("line %d: unknown setting %q", n, strings.TrimSpace(key))
		}
	}
	return c, scanner.Err()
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

func bindKey(key string) bool {
	return utf8.ValidString(key) && utf8.RuneCountInString(key) == 1 ||
		slices.Contains(strings.Fields("space enter esc tab shift-tab up down left right home end pgup pgdn"), key)
}

func keyText(key string) string {
	if key == "space" {
		return " "
	}
	return key
}
