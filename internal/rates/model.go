// Package rates is the domain layer for fetching and caching exchange rates.
//
// It defines the RateProvider abstraction together with two implementations:
// FrankfurterClient (real HTTP calls) and CachingProvider (a decorator that
// adds an on-disk cache). Commands depend only on the RateProvider interface,
// so the upstream API can be swapped without touching the rest of the program.
package rates

import "context"

// Rate is the exchange rate of a single currency pair on a given date.
type Rate struct {
	Base  string
	Quote string
	Date  string
	Value float64
}

// Currency is a currency supported by the provider.
type Currency struct {
	Code   string
	Name   string
	Symbol string
}

// RateProvider returns exchange rates and the list of supported currencies.
// Both FrankfurterClient and CachingProvider satisfy it.
type RateProvider interface {
	GetRate(ctx context.Context, from, to string) (Rate, error)
	ListCurrencies(ctx context.Context) ([]Currency, error)
}
