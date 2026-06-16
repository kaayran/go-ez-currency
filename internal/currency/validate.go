// Package currency validates and normalizes ISO 4217 currency codes and
// enforces the configured whitelist/blacklist policy.
package currency

import (
	"errors"
	"regexp"
	"strings"

	"github.com/kaayran/go-ez-currency/internal/config"
)

// Sentinel errors returned by this package. Callers compare with errors.Is.
var (
	// ErrInvalidCode means the code is not three ASCII letters.
	ErrInvalidCode = errors.New("currency code must be 3 letters")
	// ErrCurrencyBlocked means the code is disallowed by the whitelist/blacklist.
	ErrCurrencyBlocked = errors.New("currency blocked by config")
)

// codePattern matches a normalized currency code: exactly three uppercase
// ASCII letters (e.g. "USD").
var codePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// Normalize trims surrounding whitespace, upper-cases the code and validates
// its shape. It returns the cleaned code or ErrInvalidCode.
func Normalize(code string) (string, error) {
	cleaned := strings.ToUpper(strings.TrimSpace(code))
	if !codePattern.MatchString(cleaned) {
		return "", ErrInvalidCode
	}

	return cleaned, nil
}

// IsAllowed reports whether code is permitted by cfg. The blacklist takes
// priority over the whitelist:
//
//   - if code is in the blacklist            -> blocked
//   - else if the whitelist is empty         -> allowed
//   - else if code is in the whitelist       -> allowed
//   - else                                   -> blocked
//
// code is expected to already be normalized; comparison is done against
// normalized config entries so it is case-insensitive.
func IsAllowed(code string, cfg config.CurrencyConfig) error {
	if contains(cfg.Blacklist, code) {
		return ErrCurrencyBlocked
	}

	if len(cfg.Whitelist) == 0 {
		return nil
	}

	if contains(cfg.Whitelist, code) {
		return nil
	}

	return ErrCurrencyBlocked
}

// contains reports whether list holds code, comparing normalized values so
// that entries like "usd" or " usd " still match. Unparsable entries are
// ignored.
func contains(list []string, code string) bool {
	for _, item := range list {
		normalized, err := Normalize(item)
		if err != nil {
			continue
		}

		if normalized == code {
			return true
		}
	}

	return false
}
