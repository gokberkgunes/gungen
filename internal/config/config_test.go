package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gokberkgunes/belgi/term"

	"gungen/doc"
)

func TestLoadCreatesMissingFiles(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg"))
	t.Setenv("HOME", filepath.Join(root, "home"))
	dir := filepath.Join(root, "xdg", "gungen")

	got, err := Load()
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("default config = %+v, %v", got, err)
	}
	for name, sample := range map[string][]byte{"gungen.conf": doc.Settings, "input.conf": doc.Input} {
		path := filepath.Join(dir, name)
		text, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(text, sample) {
			t.Errorf("%s was not written from its sample: %v", name, err)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
			t.Errorf("%s has mode %v, %v", name, info.Mode(), err)
		}
	}
}

func TestLoadKeepsExistingFiles(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	dir := filepath.Join(root, "gungen")
	files := map[string]string{
		"gungen.conf": "week_start = sunday # preference\nmonth_cell_height = 6\n",
		"input.conf":  "n add-task\n",
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Load()
	want := Default()
	want.WeekStart, want.MonthCellHeight = time.Sunday, 6
	want.Bindings["n"] = "a"
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("config = %+v, %v; want %+v", got, err, want)
	}
	for name, text := range files {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != text {
			t.Errorf("%s changed to %q, %v", name, got, err)
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "input.conf"), []byte("n\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "input.conf")+": line 1:") {
		t.Fatalf("invalid input.conf returned %v", err)
	}
}

func settings(text string) (Config, error) {
	c := Default()
	err := parseSettings(&c, strings.NewReader(text))
	return c, err
}

func input(text string) (Config, error) {
	c := Default()
	err := parseInput(&c, strings.NewReader(text))
	return c, err
}

func TestSamplesUseDefaults(t *testing.T) {
	c := Default()
	if err := parseSettings(&c, bytes.NewReader(doc.Settings)); err != nil {
		t.Fatal(err)
	}
	if err := parseInput(&c, bytes.NewReader(doc.Input)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Fatalf("samples = %+v; want defaults", c)
	}
}

func TestInvalidMonthCellHeight(t *testing.T) {
	if _, err := settings("week_start = monday\nmonth_cell_height = 0"); err == nil ||
		!strings.Contains(err.Error(), "line 2: month_cell_height") {
		t.Fatalf("invalid height returned %v", err)
	}
}

func TestNavigationPreferences(t *testing.T) {
	got, err := input("# comment\nJ next-view\n  space   open # edit\n= today\nx none\nctrl-n next-item\n")
	want := Default().Bindings
	want["J"], want[" "], want["="], want["x"], want["ctrl-n"] = "tab", "enter", "t", Unbound, "J"
	if err != nil || !reflect.DeepEqual(got.Bindings, want) {
		t.Fatalf("bindings = %q, %v", got.Bindings, err)
	}
	for line, message := range map[string]string{
		"n":                     "expected a key and an action",
		"m add-task extra":      "expected a key and an action",
		"ctrl-c quit":           "unknown key",
		"ctrl-j quit":           "unknown key",
		"nn quit":               "unknown key",
		"m jump":                "unknown action",
		"m a":                   "unknown action",
		"n quit":                "n is already bound on line 1",
		"space toggle-done # x": "",
	} {
		_, err := input("n add-task\n" + line)
		if message == "" && err != nil || message != "" && (err == nil || !strings.HasPrefix(err.Error(), "line 2: "+message)) {
			t.Errorf("%q returned %v", line, err)
		}
	}
	if got, err := settings("enter_creates_task = true"); err != nil || !got.EnterCreatesTask {
		t.Fatalf("enter_creates_task = %+v, %v", got, err)
	}
	if _, err := settings("bind.n = a"); err == nil || !strings.Contains(err.Error(), "input.conf") {
		t.Fatalf("a binding in gungen.conf returned %v", err)
	}
}

// The sample binds every default key, in the order of the actions table,
// so a new input.conf shows the complete keymap.
func TestSampleListsDefaultBindings(t *testing.T) {
	var want, got []string
	for _, a := range actions {
		for _, key := range a.keys {
			want = append(want, key+" "+a.name)
		}
	}
	for _, line := range strings.Split(string(doc.Input), "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && !strings.HasPrefix(fields[0], "#") {
			got = append(got, fields[0]+" "+fields[1])
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sample bindings:\n%q\nwant:\n%q", got, want)
	}
}

func TestDateSettings(t *testing.T) {
	got, err := settings("date_position = Top-Right\ndate_color = #FF8800 # orange\n# date_color = blue")
	if err != nil || got.DatePosition != DateTopRight || got.DateColor != term.Hex("#ff8800") {
		t.Fatalf("date settings = %+v, %v", got, err)
	}
	for value, want := range map[string]term.Color{
		"default": 0, "magenta": term.Idx(5), "bright-blue": term.Idx(12), "grey": term.Idx(8), "214": term.Idx(214),
	} {
		if got, err := settings("date_color = " + value); err != nil || got.DateColor != want {
			t.Errorf("date_color = %s gave %v, %v; want %v", value, got.DateColor, err, want)
		}
	}
	for _, line := range []string{"date_position = middle", "date_color = 256", "date_color = pink", "date_color = #12345"} {
		if _, err := settings("week_start = monday\n" + line); err == nil || !strings.Contains(err.Error(), "line 2:") {
			t.Errorf("%q returned %v", line, err)
		}
	}
}
