// Package config loads gungen's calendar settings.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config controls the week order and Month view height.
type Config struct {
	WeekStart       time.Weekday
	MonthCellHeight int // Zero uses the available terminal height.
}

func Default() Config {
	return Config{WeekStart: time.Monday}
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
		line, _, _ := strings.Cut(scanner.Text(), "#")
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("line %d: expected key = value", n)
		}
		value = strings.ToLower(strings.TrimSpace(value))
		switch strings.TrimSpace(key) {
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
		default:
			return Config{}, fmt.Errorf("line %d: unknown setting %q", n, strings.TrimSpace(key))
		}
	}
	return c, scanner.Err()
}
