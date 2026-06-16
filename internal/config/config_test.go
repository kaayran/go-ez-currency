package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kaayran/go-ez-currency/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Parallel()

	// An empty path that points at a non-existent file must yield defaults.
	cfg, err := config.Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err != nil {
		t.Fatalf("Load returned error for missing file: %v", err)
	}

	if !cfg.Cache.Enabled {
		t.Errorf("cache.enabled default = false, want true")
	}

	if cfg.Cache.TTL != config.DefaultTTL {
		t.Errorf("cache.ttl default = %v, want %v", cfg.Cache.TTL, config.DefaultTTL)
	}

	if cfg.API.BaseURL != config.DefaultBaseURL {
		t.Errorf("api.base_url default = %q, want %q", cfg.API.BaseURL, config.DefaultBaseURL)
	}

	if len(cfg.Currencies.Whitelist) != 0 || len(cfg.Currencies.Blacklist) != 0 {
		t.Errorf("whitelist/blacklist defaults not empty: %+v", cfg.Currencies)
	}
}

func TestLoadParsesDurationAndLists(t *testing.T) {
	t.Parallel()

	// Regression test for the duration decode hook: "6h" must become a real
	// time.Duration rather than silently decoding to zero.
	content := `
cache:
  enabled: false
  ttl: 6h
currencies:
  whitelist: [USD, EUR]
  blacklist: [JPY]
api:
  base_url: "https://example.test/v2"
`
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Cache.Enabled {
		t.Errorf("cache.enabled = true, want false")
	}

	if cfg.Cache.TTL != 6*time.Hour {
		t.Errorf("cache.ttl = %v, want 6h", cfg.Cache.TTL)
	}

	if cfg.API.BaseURL != "https://example.test/v2" {
		t.Errorf("api.base_url = %q", cfg.API.BaseURL)
	}

	wantWL := []string{"USD", "EUR"}
	if len(cfg.Currencies.Whitelist) != len(wantWL) {
		t.Fatalf("whitelist = %v, want %v", cfg.Currencies.Whitelist, wantWL)
	}

	for i, c := range wantWL {
		if cfg.Currencies.Whitelist[i] != c {
			t.Errorf("whitelist[%d] = %q, want %q", i, cfg.Currencies.Whitelist[i], c)
		}
	}

	if len(cfg.Currencies.Blacklist) != 1 || cfg.Currencies.Blacklist[0] != "JPY" {
		t.Errorf("blacklist = %v, want [JPY]", cfg.Currencies.Blacklist)
	}
}

func TestLoadBadYAML(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("cache: : : not yaml"), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	if _, err := config.Load(path); err == nil {
		t.Errorf("Load returned nil error for malformed YAML")
	}
}
