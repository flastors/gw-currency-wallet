package ports

import (
	"context"
)

type WalletUsecase interface {
	GetWalletBalance(ctx context.Context, userID string) (map[string]float32, error)
	UpdateWalletBalance(ctx context.Context, userID string, currency string, amount float32, operationType string, timestamp int64) (map[string]float32, error)
	GetExchangeRates(ctx context.Context) (map[string]float32, error)
	ExchangeCurrency(ctx context.Context, userID string, fromCurrency string, toCurrency string, amount float32, timestamp int64) (map[string]float32, float32, error)
}
