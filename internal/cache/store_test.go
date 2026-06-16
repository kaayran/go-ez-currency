package cache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kaayran/go-ez-currency/internal/cache"
)

func TestSetThenGetFresh(t *testing.T) {
	t.Parallel()

	store := cache.NewStore(t.TempDir())
	want := cache.Entry{FetchedAt: time.Now(), Rate: 0.86, Date: "2026-06-16"}

	if err := store.Set("USD_EUR", want); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, ok := store.Get("USD_EUR", time.Hour)
	if !ok {
		t.Fatalf("Get: miss for a fresh entry")
	}

	if got.Rate != want.Rate || got.Date != want.Date {
		t.Errorf("Get = %+v, want rate %v date %v", got, want.Rate, want.Date)
	}
}

func TestGetExpired(t *testing.T) {
	t.Parallel()

	store := cache.NewStore(t.TempDir())
	old := cache.Entry{FetchedAt: time.Now().Add(-2 * time.Hour), Rate: 1.1, Date: "2026-06-15"}

	if err := store.Set("USD_EUR", old); err != nil {
		t.Fatalf("Set: %v", err)
	}

	if _, ok := store.Get("USD_EUR", time.Hour); ok {
		t.Errorf("Get: hit for an expired entry, want miss")
	}
}

func TestGetMissing(t *testing.T) {
	t.Parallel()

	store := cache.NewStore(t.TempDir())
	if _, ok := store.Get("USD_EUR", time.Hour); ok {
		t.Errorf("Get: hit for a missing key, want miss")
	}
}

func TestGetCorrupt(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	store := cache.NewStore(dir)

	if err := os.WriteFile(filepath.Join(dir, "USD_EUR.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	if _, ok := store.Get("USD_EUR", time.Hour); ok {
		t.Errorf("Get: hit for corrupt JSON, want miss")
	}
}

func TestGetUnsafeKey(t *testing.T) {
	t.Parallel()

	store := cache.NewStore(t.TempDir())
	if _, ok := store.Get("../escape", time.Hour); ok {
		t.Errorf("Get: accepted unsafe key, want miss")
	}

	if err := store.Set("../escape", cache.Entry{}); err == nil {
		t.Errorf("Set: accepted unsafe key, want error")
	}
}
