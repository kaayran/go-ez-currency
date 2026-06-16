package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kaayran/go-ez-currency/internal/output"
	"github.com/kaayran/go-ez-currency/internal/rates"
)

func TestResultPlain(t *testing.T) {
	t.Parallel()

	// A bytes.Buffer is not a terminal, so output must be plain (no ANSI codes).
	var buf bytes.Buffer
	r := output.New(&buf)

	r.Result(100, "USD", rates.Rate{Base: "USD", Quote: "EUR", Date: "2026-06-16", Value: 0.86186})

	got := buf.String()
	if strings.Contains(got, "\x1b[") {
		t.Errorf("output contains ANSI escape codes for non-terminal writer: %q", got)
	}

	for _, want := range []string{"100.00 USD", "86.19 EUR", "0.86186", "2026-06-16"} {
		if !strings.Contains(got, want) {
			t.Errorf("output %q missing %q", got, want)
		}
	}
}

func TestCurrenciesPlain(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	r := output.New(&buf)

	r.Currencies([]rates.Currency{
		{Code: "USD", Name: "United States Dollar", Symbol: "$"},
		{Code: "EUR", Name: "Euro", Symbol: ""},
	})

	got := buf.String()
	if !strings.Contains(got, "USD") || !strings.Contains(got, "United States Dollar ($)") {
		t.Errorf("USD line missing/incorrect: %q", got)
	}

	if !strings.Contains(got, "EUR  Euro\n") {
		t.Errorf("EUR line missing/incorrect: %q", got)
	}
}
