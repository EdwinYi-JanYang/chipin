package fx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/google/go-cmp/cmp"
	domainfx "github.com/pl3lee/chipin/api/internal/domain/fx"
	"github.com/pl3lee/chipin/api/internal/domain/money"
	gatewayfx "github.com/pl3lee/chipin/api/internal/gateway/fx"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

const providerBody = `{"amount":1.0,"base":"USD","date":"2026-11-19","rates":{"EUR":0.9213,"JPY":170.12}}`

type providerStub struct {
	requests int
	query    string
	mu       sync.Mutex
	status   int
	body     string
}

func (p *providerStub) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.requests++
		p.query = r.URL.RawQuery
		status := p.status
		body := p.body
		p.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	})
}

func (p *providerStub) snapshot() (int, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.requests, p.query
}

func newGateway(t *testing.T, stub *providerStub) (*gatewayfx.FXGatewayImpl, *miniredis.Miniredis) {
	t.Helper()

	server := httptest.NewServer(stub.handler())
	t.Cleanup(server.Close)
	miniRedis := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: miniRedis.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	return gatewayfx.NewFXGateway(server.URL, client, nil), miniRedis
}

func TestFXGatewayGetRatesFetchesAndParsesDecimalStrings(t *testing.T) {
	t.Parallel()

	stub := &providerStub{body: providerBody}
	gateway, _ := newGateway(t, stub)

	rates, err := gateway.GetRates(context.Background(), "USD")
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(domainfx.Rates{
		Base:   "USD",
		Date:   "2026-11-19",
		Quotes: map[money.Currency]string{"EUR": "0.9213", "JPY": "170.12"},
	}, rates))

	requests, query := stub.snapshot()
	require.Equal(t, 1, requests)
	require.Equal(t, "base=USD", query)
}

func TestFXGatewayGetRatesCachesForTwelveHours(t *testing.T) {
	t.Parallel()

	stub := &providerStub{body: providerBody}
	gateway, miniRedis := newGateway(t, stub)
	ctx := context.Background()

	_, err := gateway.GetRates(ctx, "USD")
	require.NoError(t, err)
	require.True(t, miniRedis.Exists("fx:latest:USD"))
	ttl := miniRedis.TTL("fx:latest:USD")
	require.Greater(t, ttl, 11*time.Hour)
	require.LessOrEqual(t, ttl, gatewayfx.CacheTTL)

	_, err = gateway.GetRates(ctx, "USD")
	require.NoError(t, err)
	requests, _ := stub.snapshot()
	require.Equal(t, 1, requests)

	miniRedis.FastForward(gatewayfx.CacheTTL + time.Minute)

	_, err = gateway.GetRates(ctx, "USD")
	require.NoError(t, err)
	requests, _ = stub.snapshot()
	require.Equal(t, 2, requests)
}

func TestFXGatewayGetRatesReportsUnavailableProvider(t *testing.T) {
	t.Parallel()

	stub := &providerStub{status: http.StatusInternalServerError}
	gateway, _ := newGateway(t, stub)

	_, err := gateway.GetRates(context.Background(), "USD")
	require.ErrorIs(t, err, domainfx.ErrRatesUnavailable)
}

func TestFXGatewayGetRatesRejectsInvalidBase(t *testing.T) {
	t.Parallel()

	stub := &providerStub{body: providerBody}
	gateway, _ := newGateway(t, stub)

	_, err := gateway.GetRates(context.Background(), "usd")
	require.True(t, errors.Is(err, domainfx.ErrInvalidBase))
	requests, _ := stub.snapshot()
	require.Zero(t, requests)
}

func TestFXGatewayGetRatesIgnoresCorruptCache(t *testing.T) {
	t.Parallel()

	stub := &providerStub{body: providerBody}
	gateway, miniRedis := newGateway(t, stub)
	require.NoError(t, miniRedis.Set("fx:latest:USD", "not json"))

	rates, err := gateway.GetRates(context.Background(), "USD")
	require.NoError(t, err)
	require.Equal(t, "2026-11-19", rates.Date)
	requests, _ := stub.snapshot()
	require.Equal(t, 1, requests)
}
