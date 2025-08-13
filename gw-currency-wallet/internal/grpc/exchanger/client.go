package exchanger

import (
	"context"
	"google.golang.org/grpc/credentials/insecure"
	"sync"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"google.golang.org/grpc"
	exppb "proto-exchange/exchange"
)

type Client struct {
	cl  exppb.ExchangeServiceClient
	cc  *ristretto.Cache[string, float32]
	mu  sync.Mutex
	ttl time.Duration
}

func New(addr string, ttl time.Duration) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	cache, err := ristretto.NewCache(&ristretto.Config[string, float32]{
		NumCounters: 1e4,
		MaxCost:     1 << 20,
		BufferItems: 64,
	})
	if err != nil {
		return nil, err
	}

	return &Client{
		cl:  exppb.NewExchangeServiceClient(conn),
		cc:  cache,
		ttl: ttl,
	}, nil
}

func (c *Client) Rate(ctx context.Context, from, to string) (float32, error) {
	key := from + "_" + to
	if v, ok := c.cc.Get(key); ok {
		return v, nil
	}

	resp, err := c.cl.GetExchangeRateForCurrency(ctx, &exppb.CurrencyRequest{
		FromCurrency: from,
		ToCurrency:   to,
	})
	if err != nil {
		return 0, err
	}

	c.cc.SetWithTTL(key, resp.Rate, 1, c.ttl)
	return resp.Rate, nil
}

func (c *Client) Rates(ctx context.Context) (map[string]float32, error) {
	resp, err := c.cl.GetExchangeRates(ctx, &exppb.Empty{})
	if err != nil {
		return nil, err
	}

	return resp.Rates, nil
}
