// Package cache is a small file-based key/value store for fetched rates.
//
// Each key maps to one JSON file holding the rate plus the time it was fetched.
// Reads tolerate any problem (missing file, corrupt JSON, expired entry) by
// reporting a miss, so a broken cache never breaks the program: the caller
// simply goes to the network. Writes are atomic (temp file + rename) so a crash
// mid-write cannot leave a half-written file behind.
package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Entry is a single cached rate record persisted as JSON.
type Entry struct {
	FetchedAt time.Time `json:"fetched_at"`
	Rate      float64   `json:"rate"`
	Date      string    `json:"date"`
}

// Store reads and writes cache entries under a single directory.
type Store struct {
	dir string
}

// safeKey limits keys to characters that are safe in a filename, guarding the
// join below against path traversal via crafted keys.
var safeKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// NewStore returns a Store rooted at dir. The directory is created lazily on
// the first successful Set.
func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// DefaultDir returns the conventional cache directory for app:
// <os-cache-dir>/<app>. It falls back to a temp-dir-based path if the OS cache
// directory cannot be determined.
func DefaultDir(app string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(os.TempDir(), app)
	}

	return filepath.Join(dir, app)
}

// Get returns the entry stored under key when it exists and is younger than
// ttl. The boolean is false on any miss: no file, unreadable file, corrupt
// JSON or an expired entry.
func (s *Store) Get(key string, ttl time.Duration) (Entry, bool) {
	path, ok := s.pathFor(key)
	if !ok {
		return Entry{}, false
	}

	data, err := os.ReadFile(path) //nolint:gosec // path is built from a validated key under s.dir
	if err != nil {
		return Entry{}, false
	}

	var e Entry
	if err := json.Unmarshal(data, &e); err != nil {
		return Entry{}, false
	}

	if time.Since(e.FetchedAt) > ttl {
		return Entry{}, false
	}

	return e, true
}

// Set writes e under key using a temp file and an atomic rename so concurrent
// or interrupted writes never expose a partial file.
func (s *Store) Set(key string, e Entry) error {
	path, ok := s.pathFor(key)
	if !ok {
		return fmt.Errorf("cache: invalid key %q", key)
	}

	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return fmt.Errorf("cache: create dir: %w", err)
	}

	data, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("cache: marshal entry: %w", err)
	}

	tmp, err := os.CreateTemp(s.dir, key+".*.tmp")
	if err != nil {
		return fmt.Errorf("cache: create temp file: %w", err)
	}

	tmpName := tmp.Name()
	// Best-effort cleanup if anything below fails before the rename succeeds.
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()

		return fmt.Errorf("cache: write temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cache: close temp file: %w", err)
	}

	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("cache: rename temp file: %w", err)
	}

	return nil
}

// pathFor returns the file path for key, or false if the key is unsafe to use
// in a filename.
func (s *Store) pathFor(key string) (string, bool) {
	if !safeKey.MatchString(key) {
		return "", false
	}

	return filepath.Join(s.dir, key+".json"), true
}
