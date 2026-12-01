// Package state manages gungen's items and database.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

type database struct {
	Version int    `json:"version"`
	Items   []Item `json:"items"`
}

// Store holds an exclusive lock on a database until Close.
type Store struct {
	path string
	lock *os.File
}

// DefaultPath returns the database path under the user's data directory.
func DefaultPath() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return "", fmt.Errorf("set XDG_DATA_HOME or HOME to an absolute path")
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "gungen", "items.json"), nil
}

func regularFile(path string, flags int) (*os.File, error) {
	fd, err := unix.Open(path, flags|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	f := os.NewFile(uintptr(fd), path)
	st, err := f.Stat()
	if err == nil && !st.Mode().IsRegular() {
		err = fmt.Errorf("%s must be a regular file", path)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// Open acquires the database lock and loads its current items.
func Open(path string) (*Store, []Item, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, nil, err
	}
	lock, err := regularFile(path+".lock", unix.O_RDWR|unix.O_CREAT)
	if err != nil {
		return nil, nil, err
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		lock.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			err = fmt.Errorf("another gungen session is using %s", path)
		}
		return nil, nil, err
	}
	s := &Store{path: path, lock: lock}
	items, err := s.load()
	if err != nil {
		s.Close()
		return nil, nil, err
	}
	return s, items, nil
}

// Close releases the database lock.
func (s *Store) Close() error { return s.lock.Close() }

func (s *Store) load() ([]Item, error) {
	f, err := regularFile(s.path, unix.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if errors.Is(err, unix.ELOOP) {
		return nil, fmt.Errorf("%s: symbolic links are not supported. Use --data with the real file path", s.path)
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	items, err := readDatabase(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.path, err)
	}
	return items, nil
}

func readDatabase(r io.Reader) ([]Item, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var db database
	if err := dec.Decode(&db); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("database file is empty")
		}
		return nil, err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after the database")
	}
	if db.Version != 1 {
		return nil, fmt.Errorf("unsupported database version %d", db.Version)
	}
	if db.Items == nil {
		return nil, fmt.Errorf("missing items list")
	}
	ids := make(map[uint64]bool, len(db.Items))
	for i, it := range db.Items {
		if err := it.Validate(); err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		if ids[it.ID] {
			return nil, fmt.Errorf("duplicate item ID %d", it.ID)
		}
		ids[it.ID] = true
	}
	return db.Items, nil
}

// Save returns an error for failures before commit. A directory sync
// failure after the rename is returned as a warning on the committed write.
func (s *Store) Save(items []Item) (warning string, err error) {
	dir, err := os.Open(filepath.Dir(s.path))
	if err != nil {
		return "", err
	}
	defer dir.Close()
	f, err := os.CreateTemp(dir.Name(), ".gungen-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if items == nil {
		items = []Item{}
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(database{Version: 1, Items: items}); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), s.path); err != nil {
		return "", err
	}
	if err := dir.Sync(); err != nil {
		return fmt.Sprintf("Saved, but directory sync failed (%v)", err), nil
	}
	return "", nil
}
