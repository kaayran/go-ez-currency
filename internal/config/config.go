// Package config defines the application configuration and how it is loaded.
//
// Configuration controls the rate cache (enabled flag + TTL), currency
// whitelist/blacklist filtering and the upstream API base URL. Values come
// from a YAML file; any missing value falls back to a sensible default, so a
// missing config file is not an error.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

// DefaultBaseURL is the upstream Frankfurter v2 endpoint used when the config
// file does not override it.
const DefaultBaseURL = "https://api.frankfurter.dev/v2"

// DefaultTTL is how long a cached rate is considered fresh by default.
const DefaultTTL = 12 * time.Hour

// AppName is the directory name used under the OS config/cache directories.
const AppName = "go-ez-currency"

// Config is the root configuration object.
type Config struct {
	Cache      CacheConfig    `mapstructure:"cache"`
	Currencies CurrencyConfig `mapstructure:"currencies"`
	API        APIConfig      `mapstructure:"api"`
}

// CacheConfig controls the on-disk rate cache.
type CacheConfig struct {
	Enabled bool          `mapstructure:"enabled"`
	TTL     time.Duration `mapstructure:"ttl"`
}

// CurrencyConfig restricts which currencies the tool will work with.
// Blacklist takes priority over Whitelist (see currency.IsAllowed).
type CurrencyConfig struct {
	Whitelist []string `mapstructure:"whitelist"`
	Blacklist []string `mapstructure:"blacklist"`
}

// APIConfig holds upstream API settings.
type APIConfig struct {
	BaseURL string `mapstructure:"base_url"`
}

// DefaultConfigPath returns the conventional config file location:
// <os-config-dir>/go-ez-currency/config.yaml. It returns an empty string if the
// OS config directory cannot be determined.
func DefaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}

	return filepath.Join(dir, AppName, "config.yaml")
}

// Load reads configuration from path. If path is empty the default location is
// used. A missing file is not an error: defaults are returned instead.
func Load(path string) (Config, error) {
	v := viper.New()
	v.SetDefault("cache.enabled", true)
	v.SetDefault("cache.ttl", DefaultTTL.String())
	v.SetDefault("currencies.whitelist", []string{})
	v.SetDefault("currencies.blacklist", []string{})
	v.SetDefault("api.base_url", DefaultBaseURL)

	if path == "" {
		path = DefaultConfigPath()
	}

	if path != "" {
		v.SetConfigFile(path)

		if err := v.ReadInConfig(); err != nil {
			// A missing file is fine (we fall back to defaults); anything else
			// (bad YAML, permissions) is a real error worth reporting.
			var notFound viper.ConfigFileNotFoundError
			if !os.IsNotExist(err) && !errors.As(err, &notFound) {
				return Config{}, fmt.Errorf("read config %q: %w", path, err)
			}
		}
	}

	var cfg Config

	// viper.Unmarshal does not turn the string "12h" into a time.Duration on its
	// own; the decode hook below performs that conversion. Without it ttl would
	// silently become zero.
	hook := mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
	)
	if err := v.Unmarshal(&cfg, viper.DecodeHook(hook)); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}

	return cfg, nil
}
