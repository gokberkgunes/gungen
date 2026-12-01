package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDatabaseDiagnostics(t *testing.T) {
	for _, tc := range []struct{ data, message string }{
		{"", "database file is empty"},
		{"{\"version\":1}", "missing items list"},
		{"{\"version\":2,\"items\":[]}", "unsupported database version 2"},
	} {
		_, err := readDatabase(strings.NewReader(tc.data))
		if err == nil || err.Error() != tc.message {
			t.Errorf("reading %q returned %v, want %q", tc.data, err, tc.message)
		}
	}
}

func TestSymlinkedDatabaseDiagnostic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "items.json")
	if err := os.Symlink(filepath.Join(dir, "real.json"), path); err != nil {
		t.Fatal(err)
	}
	s, _, err := Open(path)
	if s != nil {
		s.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "symbolic links are not supported") ||
		!strings.Contains(err.Error(), "Use --data with the real file path") {
		t.Fatalf("opening symlink returned %v", err)
	}
}
