package rates

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/kaayran/go-ez-currency/internal/cache"
	"github.com/kaayran/go-ez-currency/internal/config"
)

// CachingProvider decorates another RateProvider with an on-disk cache for
// individual rate lookups. It is itself a RateProvider, so callers cannot tell
// whether a result came from the cache or the network.
type CachingProvider struct {
	inner  RateProvider
	store  *cache.Store
	cfg    config.CacheConfig
	logger *slog.Logger
}

// NewCachingProvider wraps inner with a cache backed by store and configured by
// cfg. Cache problems are never fatal: on any miss or error it falls through to
// inner.
func NewCachingProvider(inner RateProvider, store *cache.Store, cfg config.CacheConfig) *CachingProvider {
	return &CachingProvider{
		inner:  inner,
		store:  store,
		cfg:    cfg,
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// WithLogger returns a copy of p that logs cache problems to logger. A nil
// logger is ignored.
func (p *CachingProvider) WithLogger(logger *slog.Logger) *CachingProvider {
	if logger == nil {
		return p
	}

	clone := *p
	clone.logger = logger

	return &clone
}

// GetRate returns a cached rate when caching is enabled and a fresh entry
// exists, otherwise it fetches from inner and stores the result.
func (p *CachingProvider) GetRate(ctx context.Context, from, to string) (Rate, error) {
	if !p.cfg.Enabled {
		return p.inner.GetRate(ctx, from, to)
	}

	key := from + "_" + to

	if e, ok := p.store.Get(key, p.cfg.TTL); ok {
		return Rate{Base: from, Quote: to, Date: e.Date, Value: e.Rate}, nil
	}

	rate, err := p.inner.GetRate(ctx, from, to)
	if err != nil {
		return Rate{}, err
	}

	entry := cache.Entry{FetchedAt: time.Now(), Rate: rate.Value, Date: rate.Date}
	if err := p.store.Set(key, entry); err != nil {
		// A failed write only means we lose the optimization; keep going.
		p.logger.Warn("cache write failed", slog.String("key", key), slog.Any("error", err))
	}

	return rate, nil
}

// ListCurrencies is not cached; it delegates straight to inner.
func (p *CachingProvider) ListCurrencies(ctx context.Context) ([]Currency, error) {
	return p.inner.ListCurrencies(ctx)
}
