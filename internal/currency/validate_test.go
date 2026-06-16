package currency_test

import (
	"errors"
	"testing"

	"github.com/kaayran/go-ez-currency/internal/config"
	"github.com/kaayran/go-ez-currency/internal/currency"
)

func TestNormalize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{name: "already normalized", in: "USD", want: "USD"},
		{name: "lowercase", in: "eur", want: "EUR"},
		{name: "surrounding spaces", in: "  gbp ", want: "GBP"},
		{name: "too short", in: "US", wantErr: currency.ErrInvalidCode},
		{name: "too long", in: "USDD", wantErr: currency.ErrInvalidCode},
		{name: "digits", in: "US1", wantErr: currency.ErrInvalidCode},
		{name: "empty", in: "", wantErr: currency.ErrInvalidCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := currency.Normalize(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Normalize(%q) err = %v, want %v", tt.in, err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsAllowed(t *testing.T) {
	t.Parallel()

	// Covers the full truth table: blacklist beats whitelist; empty whitelist
	// means "allow everything not blacklisted".
	tests := []struct {
		name      string
		code      string
		whitelist []string
		blacklist []string
		wantErr   error
	}{
		{
			name:      "blacklisted is blocked even if whitelisted",
			code:      "JPY",
			whitelist: []string{"JPY"},
			blacklist: []string{"JPY"},
			wantErr:   currency.ErrCurrencyBlocked,
		},
		{
			name:    "empty whitelist allows",
			code:    "USD",
			wantErr: nil,
		},
		{
			name:      "in non-empty whitelist allows",
			code:      "USD",
			whitelist: []string{"USD", "EUR"},
			wantErr:   nil,
		},
		{
			name:      "not in non-empty whitelist is blocked",
			code:      "GBP",
			whitelist: []string{"USD", "EUR"},
			wantErr:   currency.ErrCurrencyBlocked,
		},
		{
			name:      "case-insensitive blacklist match",
			code:      "JPY",
			blacklist: []string{"jpy"},
			wantErr:   currency.ErrCurrencyBlocked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.CurrencyConfig{Whitelist: tt.whitelist, Blacklist: tt.blacklist}
			if err := currency.IsAllowed(tt.code, cfg); !errors.Is(err, tt.wantErr) {
				t.Errorf("IsAllowed(%q) = %v, want %v", tt.code, err, tt.wantErr)
			}
		})
	}
}
