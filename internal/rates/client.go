package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// FrankfurterClient talks to the Frankfurter v2 API over HTTP.
type FrankfurterClient struct {
	baseURL string
	http    *http.Client
}

// frankfurterRate mirrors GET /v2/rate/{base}/{quote}:
//
//	{"date":"2026-06-16","base":"USD","quote":"EUR","rate":0.86186}
type frankfurterRate struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

// frankfurterCurrency mirrors one element of GET /v2/currencies, which is an
// array of objects.
type frankfurterCurrency struct {
	ISOCode string `json:"iso_code"`
	Name    string `json:"name"`
	Symbol  string `json:"symbol"`
}

// NewFrankfurterClient builds a client for baseURL with the given per-request
// timeout. baseURL has any trailing slash trimmed so paths join cleanly.
func NewFrankfurterClient(baseURL string, timeout time.Duration) *FrankfurterClient {
	return &FrankfurterClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
	}
}

// GetRate fetches the exchange rate for the from->to pair via
// GET /v2/rate/{from}/{to}.
func (c *FrankfurterClient) GetRate(ctx context.Context, from, to string) (Rate, error) {
	endpoint := fmt.Sprintf("%s/rate/%s/%s", c.baseURL, url.PathEscape(from), url.PathEscape(to))

	var payload frankfurterRate
	if err := c.getJSON(ctx, endpoint, &payload); err != nil {
		return Rate{}, fmt.Errorf("get rate %s->%s: %w", from, to, err)
	}

	return Rate{
		Base:  payload.Base,
		Quote: payload.Quote,
		Date:  payload.Date,
		Value: payload.Rate,
	}, nil
}

// ListCurrencies fetches the supported currencies via GET /v2/currencies.
func (c *FrankfurterClient) ListCurrencies(ctx context.Context) ([]Currency, error) {
	endpoint := c.baseURL + "/currencies"

	var payload []frankfurterCurrency
	if err := c.getJSON(ctx, endpoint, &payload); err != nil {
		return nil, fmt.Errorf("list currencies: %w", err)
	}

	currencies := make([]Currency, 0, len(payload))
	for _, item := range payload {
		currencies = append(currencies, Currency{
			Code:   item.ISOCode,
			Name:   item.Name,
			Symbol: item.Symbol,
		})
	}

	return currencies, nil
}

// getJSON performs a GET against endpoint and decodes a 200 response body into
// out. Any transport error or non-200 status is reported as ErrAPIUnavailable.
func (c *FrankfurterClient) getJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrAPIUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		// Drain a little of the body so the message is useful but bounded.
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 256))

		return statusError(resp.StatusCode, snippet)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: decode response: %s", ErrAPIUnavailable, err)
	}

	return nil
}

// statusError maps a non-200 response to a sentinel error. The Frankfurter API
// reports an unknown currency with 422 (and 404 for some routes), carrying a
// JSON body like {"status":422,"message":"invalid currency: ZZZ"}; those mean
// the currency, not the service, is the problem. Anything else (5xx, etc.) is
// treated as the service being unavailable.
func statusError(status int, body []byte) error {
	message := apiErrorMessage(body)

	switch status {
	case http.StatusNotFound, http.StatusUnprocessableEntity:
		return fmt.Errorf("%w: %s", ErrUnsupportedCurrency, message)
	default:
		return fmt.Errorf("%w: status %d: %s", ErrAPIUnavailable, status, message)
	}
}

// apiErrorMessage extracts the "message" field from a Frankfurter error body,
// falling back to the trimmed raw body when it is not the expected JSON shape.
func apiErrorMessage(body []byte) string {
	var payload struct {
		Message string `json:"message"`
	}

	if err := json.Unmarshal(body, &payload); err == nil && payload.Message != "" {
		return payload.Message
	}

	return strings.TrimSpace(string(body))
}
