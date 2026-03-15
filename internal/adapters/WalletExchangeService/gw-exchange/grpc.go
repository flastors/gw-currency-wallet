package gw_exchange

import (
	"context"
	"fmt"
	"github.com/flastors/gw-currency-wallet/internal/config"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"time"

	pb "github.com/flastors/gw-exchange-proto/exchange"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

type Client struct {
	conn   *grpc.ClientConn
	client pb.ExchangeServiceClient
	cfg    config.ExchangeServiceConfig
	logger *logging.Logger
}

func NewClient(cfg config.ExchangeServiceConfig, logger *logging.Logger) (*Client, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = time.Second * 10
	}
	transportCreds := insecure.NewCredentials()
	if cfg.EnableTLS {
		creds, err := credentials.NewClientTLSFromFile(cfg.TLSCertFile, "")
		if err != nil {
			return nil, fmt.Errorf("failed to load TLS credentials: %w", err)
		}
		transportCreds = creds
	}
	grpcOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(transportCreds),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                cfg.KeepAliveTime,
			Timeout:             cfg.KeepAliveTimeout,
			PermitWithoutStream: true,
		}),
		grpc.WithChainUnaryInterceptor(
			unaryLoggerInterceptor(logger),
			unaryTimeoutInterceptor(cfg.Timeout),
		),
	}
	conn, err := grpc.NewClient(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), grpcOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}
	return &Client{
		conn:   conn,
		client: pb.NewExchangeServiceClient(conn),
		cfg:    cfg,
		logger: logger,
	}, nil
}

func (c *Client) GetExchangeRates(ctx context.Context) (map[string]float32, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var lastErr error
	for attempt := 0; attempt < c.cfg.MaxRetries; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)

		resp, err := c.client.GetExchangeRates(reqCtx, &pb.Empty{})
		cancel()
		if err == nil {
			return resp.Rates, nil
		}
		lastErr = err
		c.logger.WarnWithReqID(ctx, "GetExchangeRates attempt failed",
			"attempt", attempt+1,
			"error", err)

		time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
	}
	return nil, fmt.Errorf("GetExchangeRates failed after %d attempts: %w",
		c.cfg.MaxRetries, lastErr)
}

func (c *Client) GetExchangeRateForCurrency(ctx context.Context, fromCurrency, toCurrency string) (float32, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var lastErr error
	for attempt := 0; attempt < c.cfg.MaxRetries; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)

		resp, err := c.client.GetExchangeRateForCurrency(reqCtx, &pb.CurrencyRequest{
			FromCurrency: fromCurrency,
			ToCurrency:   toCurrency,
		})
		cancel()

		if err == nil {
			return resp.Rate, nil
		}

		lastErr = err
		c.logger.WarnWithReqID(ctx, "GetExchangeRateForCurrency attempt failed",
			"attempt", attempt+1,
			"from", fromCurrency,
			"to", toCurrency,
			"error", err)

		time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
	}

	return 0, fmt.Errorf("GetExchangeRateForCurrency failed after %d attempts: %w",
		c.cfg.MaxRetries, lastErr)
}

func (c *Client) Close() error {
	return c.conn.Close()
}
