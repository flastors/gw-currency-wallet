package wallet

import (
	"context"
	"github.com/flastors/gw-currency-wallet/internal/config"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockExchangeService struct{ mock.Mock }

type mockNotificator struct{ mock.Mock }

type mockExchangeCache struct{ mock.Mock }

func (m *mockExchangeService) GetExchangeRates(ctx context.Context) (map[string]float32, error) {
	args := m.Called(ctx)
	rates, _ := args.Get(0).(map[string]float32)
	return rates, args.Error(1)
}

func (m *mockExchangeService) GetExchangeRateForCurrency(ctx context.Context, fromCurrency, toCurrency string) (float32, error) {
	args := m.Called(ctx, fromCurrency, toCurrency)
	rate, _ := args.Get(0).(float32)
	return rate, args.Error(1)
}

func (m *mockNotificator) Send(walletID string, amount float32) { m.Called(walletID, amount) }

func (m *mockExchangeCache) Get(key, fromCurrency, toCurrency string) (float32, bool) {
	args := m.Called(key, fromCurrency, toCurrency)
	rate, _ := args.Get(0).(float32)
	ok, _ := args.Get(1).(bool)
	return rate, ok
}

func (m *mockExchangeCache) Set(key, fromCurrency, toCurrency string, rate float32) {
	m.Called(key, fromCurrency, toCurrency, rate)
}

type mockWalletRepository struct{ mock.Mock }

func (m *mockWalletRepository) FindByID(ctx context.Context, walletID uuid.UUID) (*Wallet, error) {
	args := m.Called(ctx, walletID)
	wal, _ := args.Get(0).(*Wallet)
	return wal, args.Error(1)
}

func (m *mockWalletRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	args := m.Called(ctx, userID)
	wal, _ := args.Get(0).(*Wallet)
	return wal, args.Error(1)
}

func (m *mockWalletRepository) UpdateBalance(ctx context.Context, userID uuid.UUID, currency string, amount float32, isNegative bool) error {
	args := m.Called(ctx, userID, currency, amount, isNegative)
	return args.Error(0)
}

func (m *mockWalletRepository) UpdateBalances(ctx context.Context, walletID uuid.UUID, arg *ExchangeCurrencies) error {
	args := m.Called(ctx, walletID, arg)
	return args.Error(0)
}

func TestGetWalletBalance_returnsBalanceForAvailableCurrencies(t *testing.T) {
	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{
		AvailableCurrencies: map[string]bool{
			"USD": true,
			"EUR": true,
			"RUB": true,
		},
	}
	logger, _ := logging.New("error", "")

	userID := uuid.New()
	repo.On("FindByUserID", ctx, userID).Return(&Wallet{
		UserID: userID,
		Balances: []*WalletBalance{
			{Currency: "USD", Amount: 10},
			{Currency: "RUB", Amount: 1000},
		},
	}, nil)

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	balance, err := usecase.GetWalletBalance(ctx, userID.String())

	assert.NoError(t, err)
	assert.Equal(t, float32(10), balance["USD"])
	assert.Equal(t, float32(0), balance["EUR"])
	assert.Equal(t, float32(1000), balance["RUB"])
	repo.AssertExpectations(t)
}

func TestGetWalletBalance_returnsErrorForInvalidUUID(t *testing.T) {
	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{AvailableCurrencies: map[string]bool{"USD": true}}
	logger, _ := logging.New("error", "")

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	balance, err := usecase.GetWalletBalance(ctx, "invalid-uuid")

	assert.ErrorIs(t, err, ErrInvalidUserID)
	assert.Nil(t, balance)
	repo.AssertNotCalled(t, "FindByUserID", mock.Anything, mock.Anything)
}

func TestUpdateWalletBalanceDepositSuccessfully(t *testing.T) {

	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{AvailableCurrencies: map[string]bool{"USD": true}, AmountToNotify: 50}
	logger, _ := logging.New("error", "")

	userID := uuid.New()
	walID := uuid.New()
	repo.On("FindByUserID", ctx, userID).
		Return(&Wallet{ID: walID, UserID: userID, Balances: []*WalletBalance{{Currency: "USD", Amount: 0}}}, nil).
		Twice()
	repo.On("UpdateBalance", mock.Anything, mock.Anything, "USD", float32(50), false).Return(nil).Once()
	notificator.On("Send", mock.Anything, float32(50)).Return().Once()

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	shardedService := NewShardedWalletService(repo)
	usecase.service = shardedService

	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = shardedService.Stop(stopCtx)
	})

	balance, err := usecase.UpdateWalletBalance(ctx, userID.String(), "usd", 50, OPERATION_TYPE_DEPOSIT, time.Now().Unix())

	assert.NoError(t, err)
	assert.NotNil(t, balance)
	repo.AssertExpectations(t)
}

func TestUpdateWalletBalanceInvalidOperationType(t *testing.T) {
	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{AvailableCurrencies: map[string]bool{"USD": true}}
	logger, _ := logging.New("error", "")

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	_, err := usecase.UpdateWalletBalance(ctx, uuid.New().String(), "USD", 50, "INVALID_OPERATION", time.Now().Unix())

	assert.ErrorIs(t, err, ErrInvalidOperationType)
}

func TestWalletUsecase_ExchangeCurrency(t *testing.T) {
	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{
		AvailableCurrencies: map[string]bool{
			"USD": true,
			"EUR": true,
			"RUB": true,
		},
	}
	logger, _ := logging.New("error", "")

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	fromCurrency := "USD"
	toCurrency := "EUR"
	amount := float32(50)
	userID := uuid.New()
	walletID := uuid.New()
	cache.On("Get", mock.Anything, "USD", "EUR").Return(float32(0.85), true).Once()
	exchange.On("GetExchangeRateForCurrency", mock.Anything, "USD", "EUR").Return(float32(0.85), nil).Once()
	repo.On("FindByUserID", mock.Anything, userID).Return(&Wallet{ID: walletID, UserID: userID, Balances: []*WalletBalance{{Currency: "USD", Amount: 100}, {Currency: "EUR", Amount: 50}}}, nil).Twice()
	repo.On("UpdateBalances", mock.Anything, walletID, mock.Anything).Return(nil).Once()
	balance, newAmount, err := usecase.ExchangeCurrency(ctx, userID.String(), fromCurrency, toCurrency, amount, time.Now().Unix())
	newAmountExpected := amount * 0.85

	assert.NoError(t, err)
	assert.Equal(t, newAmountExpected, newAmount)
	assert.NotNil(t, balance)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestUpdateWalletBalance_returnsErrorForInvalidCurrency(t *testing.T) {
	ctx := context.Background()
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{AvailableCurrencies: map[string]bool{"USD": true}}
	logger, _ := logging.New("error", "")

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	_, err := usecase.UpdateWalletBalance(ctx, uuid.New().String(), "RUB", 10, OPERATION_TYPE_DEPOSIT, time.Now().Unix())

	assert.ErrorIs(t, err, ErrInvalidCurrency)
}

func TestDefaultBalanceMap_returnsMapWithZeroBalances(t *testing.T) {
	repo := new(mockWalletRepository)
	exchange := new(mockExchangeService)
	notificator := new(mockNotificator)
	cache := new(mockExchangeCache)
	cfg := config.AppConfig{AvailableCurrencies: map[string]bool{"USD": true, "EUR": true, "RUB": true}}
	logger, _ := logging.New("error", "")

	usecase := NewWalletUsecase(repo, exchange, cache, notificator, cfg, logger)
	balanceMap := usecase.defaultBalanceMap()

	for currency := range cfg.AvailableCurrencies {
		assert.Equal(t, float32(0), balanceMap[currency])
	}
}
