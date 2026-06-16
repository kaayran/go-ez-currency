package rates_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kaayran/go-ez-currency/internal/cache"
	"github.com/kaayran/go-ez-currency/internal/config"
	"github.com/kaayran/go-ez-currency/internal/rates"
)

// fakeProvider is an in-memory RateProvider that counts calls so tests can
// assert whether the cache served a request or it reached the provider.
type fakeProvider struct {
	rate       rates.Rate
	err        error
	rateCalls  int
	listCalls  int
	currencies []rates.Currency
}

func (f *fakeProvider) GetRate(_ context.Context, _, _ string) (rates.Rate, error) {
	f.rateCalls++

	return f.rate, f.err
}

func (f *fakeProvider) ListCurrencies(_ context.Context) ([]rates.Currency, error) {
	f.listCalls++

	return f.currencies, f.err
}

func TestCachingHitAvoidsProvider(t *testing.T) {
	t.Parallel()

	fake := &fakeProvider{rate: rates.Rate{Base: "USD", Quote: "EUR", Date: "2026-06-16", Value: 0.86}}
	store := cache.NewStore(t.TempDir())
	cfg := config.CacheConfig{Enabled: true, TTL: time.Hour}
	provider := rates.NewCachingProvider(fake, store, cfg)

	// First call misses and reaches the provider.
	if _, err := provider.GetRate(context.Background(), "USD", "EUR"); err != nil {
		t.Fatalf("first GetRate: %v", err)
	}

	// Second call should be served from the cache.
	got, err := provider.GetRate(context.Background(), "USD", "EUR")
	if err != nil {
		t.Fatalf("second GetRate: %v", err)
	}

	if fake.rateCalls != 1 {
		t.Errorf("provider called %d times, want 1 (second served from cache)", fake.rateCalls)
	}

	if got.Value != 0.86 || got.Date != "2026-06-16" {
		t.Errorf("cached rate = %+v", got)
	}
}

func TestCachingDisabledAlwaysHitsProvider(t *testing.T) {
	t.Parallel()

	fake := &fakeProvider{rate: rates.Rate{Value: 1.2}}
	store := cache.NewStore(t.TempDir())
	cfg := config.CacheConfig{Enabled: false, TTL: time.Hour}
	provider := rates.NewCachingProvider(fake, store, cfg)

	for range 3 {
		if _, err := provider.GetRate(context.Background(), "USD", "EUR"); err != nil {
			t.Fatalf("GetRate: %v", err)
		}
	}

	if fake.rateCalls != 3 {
		t.Errorf("provider called %d times, want 3 (cache disabled)", fake.rateCalls)
	}
}

func TestCachingPropagatesProviderError(t *testing.T) {
	t.Parallel()

	fake := &fakeProvider{err: rates.ErrAPIUnavailable}
	store := cache.NewStore(t.TempDir())
	cfg := config.CacheConfig{Enabled: true, TTL: time.Hour}
	provider := rates.NewCachingProvider(fake, store, cfg)

	if _, err := provider.GetRate(context.Background(), "USD", "EUR"); !errors.Is(err, rates.ErrAPIUnavailable) {
		t.Errorf("GetRate error = %v, want ErrAPIUnavailable", err)
	}
}

func TestCachingListPassesThrough(t *testing.T) {
	t.Parallel()

	fake := &fakeProvider{currencies: []rates.Currency{{Code: "USD"}}}
	store := cache.NewStore(t.TempDir())
	cfg := config.CacheConfig{Enabled: true, TTL: time.Hour}
	provider := rates.NewCachingProvider(fake, store, cfg)

	for range 2 {
		if _, err := provider.ListCurrencies(context.Background()); err != nil {
			t.Fatalf("ListCurrencies: %v", err)
		}
	}

	if fake.listCalls != 2 {
		t.Errorf("ListCurrencies reached provider %d times, want 2 (not cached)", fake.listCalls)
	}
}
