package rates_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kaayran/go-ez-currency/internal/rates"
)

func TestFrankfurterGetRate(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rate/USD/EUR" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"date":"2026-06-16","base":"USD","quote":"EUR","rate":0.86186}`))
	}))
	defer srv.Close()

	client := rates.NewFrankfurterClient(srv.URL, 5*time.Second)

	rate, err := client.GetRate(context.Background(), "USD", "EUR")
	if err != nil {
		t.Fatalf("GetRate: %v", err)
	}

	if rate.Base != "USD" || rate.Quote != "EUR" || rate.Date != "2026-06-16" {
		t.Errorf("rate metadata = %+v", rate)
	}

	if rate.Value != 0.86186 {
		t.Errorf("rate value = %v, want 0.86186", rate.Value)
	}
}

func TestFrankfurterListCurrencies(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/currencies" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}

		_, _ = w.Write([]byte(`[
			{"iso_code":"AED","iso_numeric":"784","name":"United Arab Emirates Dirham","symbol":"د.إ"},
			{"iso_code":"USD","iso_numeric":"840","name":"United States Dollar","symbol":"$"}
		]`))
	}))
	defer srv.Close()

	client := rates.NewFrankfurterClient(srv.URL, 5*time.Second)

	list, err := client.ListCurrencies(context.Background())
	if err != nil {
		t.Fatalf("ListCurrencies: %v", err)
	}

	if len(list) != 2 {
		t.Fatalf("got %d currencies, want 2", len(list))
	}

	if list[1].Code != "USD" || list[1].Name != "United States Dollar" || list[1].Symbol != "$" {
		t.Errorf("currency[1] = %+v", list[1])
	}
}

func TestFrankfurterUnsupportedCurrency(t *testing.T) {
	t.Parallel()

	// The real API answers an unknown currency with 422 and a JSON message;
	// 404 is handled the same way. Both must surface as ErrUnsupportedCurrency.
	for _, status := range []int{http.StatusUnprocessableEntity, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"status":422,"message":"invalid currency: ZZZ"}`))
			}))
			defer srv.Close()

			client := rates.NewFrankfurterClient(srv.URL, 5*time.Second)

			_, err := client.GetRate(context.Background(), "USD", "ZZZ")
			if !errors.Is(err, rates.ErrUnsupportedCurrency) {
				t.Errorf("GetRate error = %v, want ErrUnsupportedCurrency", err)
			}
		})
	}
}

func TestFrankfurterServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := rates.NewFrankfurterClient(srv.URL, 5*time.Second)

	if _, err := client.GetRate(context.Background(), "USD", "EUR"); !errors.Is(err, rates.ErrAPIUnavailable) {
		t.Errorf("GetRate error = %v, want ErrAPIUnavailable", err)
	}
}

func TestFrankfurterTimeout(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := rates.NewFrankfurterClient(srv.URL, 10*time.Millisecond)

	if _, err := client.GetRate(context.Background(), "USD", "EUR"); !errors.Is(err, rates.ErrAPIUnavailable) {
		t.Errorf("GetRate error = %v, want ErrAPIUnavailable", err)
	}
}
