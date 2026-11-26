// Package fx fetches exchange rates over HTTP and caches them in Redis for
// twelve hours. Rates are kept as the provider's decimal strings; nothing here
// converts them to floats.
package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainfx "github.com/pl3lee/chipin/api/internal/domain/fx"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	"github.com/redis/go-redis/v9"
)

// CacheTTL is how long a base currency's rates stay in Redis.
const CacheTTL = 12 * time.Hour

const maxResponseBytes = 1 << 20

// FXGatewayImpl fetches rates from a Frankfurter-compatible provider and keeps
// them in Redis for twelve hours per base currency.
type FXGatewayImpl struct {
	baseURL     string
	redisClient redis.Cmdable
	httpClient  *http.Client
}

func NewFXGateway(baseURL string, redisClient redis.Cmdable, httpClient *http.Client) *FXGatewayImpl {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &FXGatewayImpl{
		baseURL:     strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		redisClient: redisClient,
		httpClient:  httpClient,
	}
}

// GetRates returns the base currency's table, from Redis when it is cached and
// from the provider otherwise. A failed cache write still returns the fetched
// rates; the next call simply fetches again.
func (g *FXGatewayImpl) GetRates(ctx context.Context, base money.Currency) (domainfx.Rates, error) {
	if !base.Valid() {
		return domainfx.Rates{}, fmt.Errorf("%w: %q", domainfx.ErrInvalidBase, base)
	}
	if cached, ok := g.cachedRates(ctx, base); ok {
		return cached, nil
	}

	fetched, err := g.fetchRates(ctx, base)
	if err != nil {
		return domainfx.Rates{}, err
	}
	g.storeRates(ctx, base, fetched)

	return fetched, nil
}

func (g *FXGatewayImpl) cachedRates(ctx context.Context, base money.Currency) (domainfx.Rates, bool) {
	if g.redisClient == nil {
		return domainfx.Rates{}, false
	}
	payload, err := g.redisClient.Get(ctx, cacheKey(base)).Bytes()
	if err != nil {
		return domainfx.Rates{}, false
	}
	var cached cachedRates
	if err := json.Unmarshal(payload, &cached); err != nil {
		return domainfx.Rates{}, false
	}
	quotes := make(map[money.Currency]string, len(cached.Rates))
	for code, quote := range cached.Rates {
		quotes[money.Currency(code)] = quote
	}
	rates, err := domainfx.NewRates(base, cached.Date, quotes)
	if err != nil {
		return domainfx.Rates{}, false
	}
	return rates, true
}

func (g *FXGatewayImpl) storeRates(ctx context.Context, base money.Currency, rates domainfx.Rates) {
	if g.redisClient == nil {
		return
	}
	quotes := make(map[string]string, len(rates.Quotes))
	for currency, quote := range rates.Quotes {
		quotes[currency.String()] = quote
	}
	payload, err := json.Marshal(cachedRates{Date: rates.Date, Rates: quotes})
	if err != nil {
		return
	}
	_ = g.redisClient.Set(ctx, cacheKey(base), payload, CacheTTL).Err()
}

func (g *FXGatewayImpl) fetchRates(ctx context.Context, base money.Currency) (domainfx.Rates, error) {
	endpoint := g.baseURL + "/v1/latest?base=" + url.QueryEscape(base.String())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return domainfx.Rates{}, fmt.Errorf("build fx rates request: %w: %v", domainfx.ErrRatesUnavailable, err)
	}
	response, err := g.httpClient.Do(request)
	if err != nil {
		return domainfx.Rates{}, fmt.Errorf("fetch fx rates: %w: %v", domainfx.ErrRatesUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return domainfx.Rates{}, fmt.Errorf("fetch fx rates: %w: status %d", domainfx.ErrRatesUnavailable, response.StatusCode)
	}

	var body latestResponse
	decoder := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes))
	if err := decoder.Decode(&body); err != nil {
		return domainfx.Rates{}, fmt.Errorf("decode fx rates: %w: %v", domainfx.ErrRatesUnavailable, err)
	}
	quotes := make(map[money.Currency]string, len(body.Rates))
	for code, quote := range body.Rates {
		quotes[money.Currency(code)] = quote.String()
	}
	rates, err := domainfx.NewRates(base, body.Date, quotes)
	if err != nil {
		return domainfx.Rates{}, fmt.Errorf("validate fx rates: %w: %v", domainfx.ErrRatesUnavailable, err)
	}
	return rates, nil
}

func cacheKey(base money.Currency) string {
	return "fx:latest:" + base.String()
}

// latestResponse is the provider's document. Rates are json.Number so the
// provider's decimal text is kept exactly instead of passing through a float.
type latestResponse struct {
	Base  string                 `json:"base"`
	Date  string                 `json:"date"`
	Rates map[string]json.Number `json:"rates"`
}

type cachedRates struct {
	Date  string            `json:"date"`
	Rates map[string]string `json:"rates"`
}
