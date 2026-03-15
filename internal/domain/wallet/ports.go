package wallet

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrWalletNotFound       error = errors.New("wallet not found")
	ErrInvalidUserID        error = errors.New("invalid user ID")
	ErrInvalidOperationType error = errors.New("invalid operation type")
	ErrInsufficientFunds    error = errors.New("insufficient funds")
	ErrInvalidCurrency      error = errors.New("invalid currency")
	ErrInvalidAmount        error = errors.New("invalid amount")
)

const OPERATION_TYPE_DEPOSIT = "DEPOSIT"
const OPERATION_TYPE_WITHDRAW = "WITHDRAW"

type WalletRepository interface {
	FindByID(ctx context.Context, walletID uuid.UUID) (*Wallet, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	UpdateBalance(ctx context.Context, walletID uuid.UUID, currency string, amount float32, isNegative bool) error
	UpdateBalances(ctx context.Context, walletID uuid.UUID, arg *ExchangeCurrencies) error
}

type ExchangeService interface {
	GetExchangeRates(ctx context.Context) (map[string]float32, error)
	GetExchangeRateForCurrency(ctx context.Context, fromCurrency, toCurrency string) (float32, error)
}

type WalletNotificator interface {
	Send(walletID string, amount float32)
}

type WalletExchangeCache interface {
	Get(key string, fromCurrency string, toCurrency string) (float32, bool)
	Set(key string, fromCurrency string, toCurrency string, rate float32)
}
