package rates

import "errors"

// Sentinel errors for the rates domain. Callers compare with errors.Is; the
// concrete failures wrap these with %w to add context.
var (
	// ErrAPIUnavailable means the upstream API could not be reached or returned
	// an unexpected (non-200) response.
	ErrAPIUnavailable = errors.New("rates API unavailable")
	// ErrUnsupportedCurrency means the provider does not know the requested
	// currency.
	ErrUnsupportedCurrency = errors.New("currency not supported by provider")
)
