package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gokberkgunes/belgi/term"
)

func TestLoadXDGConfig(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg"))
	t.Setenv("HOME", filepath.Join(root, "home"))
	dir := filepath.Join(root, "xdg", "gungen")

	got, err := Load()
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("default config = %+v, %v", got, err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("config directory was not created: %v", err)
	}

	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte("week_start = sunday # preference\nmonth_cell_height = 6\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err = Load()
	want := Default()
	want.WeekStart, want.MonthCellHeight = time.Sunday, 6
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("config = %+v, %v; want %+v", got, err, want)
	}
}

func TestSampleUsesDefaults(t *testing.T) {
	file, err := os.Open("../../doc/config")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if got, err := parse(file); err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("sample config = %+v, %v; want defaults", got, err)
	}
}

func TestInvalidMonthCellHeight(t *testing.T) {
	if _, err := parse(strings.NewReader("week_start = monday\nmonth_cell_height = 0")); err == nil ||
		!strings.Contains(err.Error(), "line 2: month_cell_height") {
		t.Fatalf("invalid height returned %v", err)
	}
}

func TestNavigationPreferences(t *testing.T) {
	got, err := parse(strings.NewReader("bind.N = H\nbind.space = enter\nenter_creates_task = true"))
	if err != nil || got.Bindings["N"] != "H" || got.Bindings[" "] != "enter" || !got.EnterCreatesTask {
		t.Fatalf("navigation preferences = %+v, %v", got, err)
	}
}

func TestDateSettings(t *testing.T) {
	got, err := parse(strings.NewReader("date_position = Top-Right\ndate_color = #FF8800 # orange\n# date_color = blue"))
	if err != nil || got.DatePosition != DateTopRight || got.DateColor != term.Hex("#ff8800") {
		t.Fatalf("date settings = %+v, %v", got, err)
	}
	for value, want := range map[string]term.Color{
		"default": 0, "magenta": term.Idx(5), "bright-blue": term.Idx(12), "grey": term.Idx(8), "214": term.Idx(214),
	} {
		if got, err := parse(strings.NewReader("date_color = " + value)); err != nil || got.DateColor != want {
			t.Errorf("date_color = %s gave %v, %v; want %v", value, got.DateColor, err, want)
		}
	}
	for _, line := range []string{"date_position = middle", "date_color = 256", "date_color = pink", "date_color = #12345"} {
		if _, err := parse(strings.NewReader("week_start = monday\n" + line)); err == nil || !strings.Contains(err.Error(), "line 2:") {
			t.Errorf("%q returned %v", line, err)
		}
	}
}
