package wallet

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/config"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"strings"

	"github.com/google/uuid"
)

type walletUsecase struct {
	WalletRepo    WalletRepository
	service       ShardedWalletService
	exchangeSvc   ExchangeService
	exchangeCache WalletExchangeCache
	notificator   WalletNotificator
	cfg           config.AppConfig
	logger        *logging.Logger
}

func NewWalletUsecase(walletRepo WalletRepository, exchangeSvc ExchangeService, exchangeCache WalletExchangeCache, notificator WalletNotificator, cfg config.AppConfig, logger *logging.Logger) *walletUsecase {
	shardeWalletService := NewShardedWalletService(walletRepo)
	return &walletUsecase{
		WalletRepo:    walletRepo,
		service:       shardeWalletService,
		exchangeSvc:   exchangeSvc,
		exchangeCache: exchangeCache,
		notificator:   notificator,
		cfg:           cfg,
		logger:        logger,
	}
}

// Бизнес-логика получения кошелька
func (u *walletUsecase) GetWalletBalance(ctx context.Context, userID string) (map[string]float32, error) {
	u.logger.Debug(ctx, "walletUsecase.GetWallet called", "user_id", userID)
	parsedID, err := validateUUID(userID)
	if err != nil {
		return nil, err
	}

	wal, err := u.WalletRepo.FindByUserID(ctx, parsedID)

	if err != nil {
		return nil, err
	}

	balance := u.defaultBalanceMap()
	for _, b := range wal.Balances {
		balance[b.Currency] = b.Amount
	}
	return balance, nil
}

// Бизнес-логика обновления баланса кошелька
func (u *walletUsecase) UpdateWalletBalance(ctx context.Context, userID string, currency string, amount float32, operationType string, timestamp int64) (map[string]float32, error) {
	u.logger.Debug(ctx, "walletUsecase.UpdateWalletBalance called", "user_id", userID, "currency", currency, "amount", amount, "operation_type", operationType, "timestamp", timestamp)

	// Валидация входных данных
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	currency = strings.ToUpper(currency)
	_, ok := u.cfg.AvailableCurrencies[currency]
	if !ok {
		return nil, ErrInvalidCurrency
	}

	parsedID, err := validateUUID(userID)
	if err != nil {
		return nil, err
	}

	if operationType != OPERATION_TYPE_DEPOSIT && operationType != OPERATION_TYPE_WITHDRAW {
		return nil, ErrInvalidOperationType
	}
	isNegative := operationType == OPERATION_TYPE_WITHDRAW

	// Получение кошелька, либо его создание, если он не существует
	wal, err := u.WalletRepo.FindByUserID(ctx, parsedID)
	if err != nil {
		return nil, err
	}

	// Если операция - это списание, проверяем, достаточно ли средств на кошельке
	if isNegative {
		for _, b := range wal.Balances {
			if b.Currency == currency {
				if b.Amount < amount {
					return nil, ErrInsufficientFunds
				}
			}
		}
	}

	// Обновление баланса кошелька
	if err := u.service.UpdateBalance(ctx, wal.ID, currency, amount, isNegative, timestamp); err != nil {
		return nil, err
	}

	if amount >= u.cfg.AmountToNotify {
		go u.notificator.Send(wal.ID.String(), amount)
	}
	wal, err = u.WalletRepo.FindByUserID(ctx, parsedID)
	if err != nil {
		return nil, err
	}

	newBalance := u.defaultBalanceMap()
	for _, b := range wal.Balances {
		newBalance[b.Currency] = b.Amount
	}
	return newBalance, nil
}

// Бизнес-логика получения курсов валют
func (u *walletUsecase) GetExchangeRates(ctx context.Context) (map[string]float32, error) {
	u.logger.Debug(ctx, "walletUsecase.GetExchangeRates called")
	return u.exchangeSvc.GetExchangeRates(ctx)
}

// Бизнес-логика обмена валют в кошельке
func (u *walletUsecase) ExchangeCurrency(ctx context.Context, userID string, fromCurrency string, toCurrency string, amount float32, timestamp int64) (map[string]float32, float32, error) {
	u.logger.Debug(ctx, "walletUsecase.ExchangeCurrency called", "user_id", userID, "from_currency", fromCurrency, "to_currency", toCurrency, "amount", amount, "timestamp", timestamp)

	if amount <= 0 {
		return nil, 0, ErrInvalidAmount
	}
	fromCurrency = strings.ToUpper(fromCurrency)
	_, ok := u.cfg.AvailableCurrencies[fromCurrency]
	if !ok {
		return nil, 0, ErrInvalidCurrency
	}
	toCurrency = strings.ToUpper(toCurrency)
	_, ok = u.cfg.AvailableCurrencies[toCurrency]
	if !ok {
		return nil, 0, ErrInvalidCurrency
	}
	if fromCurrency == toCurrency {
		return nil, 0, ErrInvalidCurrency
	}

	rate, ok := u.exchangeCache.Get(userID, fromCurrency, toCurrency)
	if !ok {
		var err error
		rate, err = u.exchangeSvc.GetExchangeRateForCurrency(ctx, fromCurrency, toCurrency)
		if err != nil {
			return nil, 0, err
		}
		u.exchangeCache.Set(userID, fromCurrency, toCurrency, rate)
	} else {
		u.logger.Debug(ctx, "Exchange rate found in cache", "user_id", userID, "from_currency", fromCurrency, "to_currency", toCurrency, "rate", rate)
	}

	parsedID, err := validateUUID(userID)
	if err != nil {
		return nil, 0, err
	}

	wal, err := u.WalletRepo.FindByUserID(ctx, parsedID)
	if err != nil {
		return nil, 0, err
	}

	if len(wal.Balances) == 0 {
		return nil, 0, ErrInsufficientFunds
	}
	for _, b := range wal.Balances {
		if b.Currency == fromCurrency {
			if b.Amount < amount {
				return nil, 0, ErrInsufficientFunds
			}
			break
		}
	}
	newAmount := amount * rate

	err = u.service.UpdateBalances(ctx, wal.ID, &ExchangeCurrencies{
		FromCurrency: fromCurrency,
		ToCurrency:   toCurrency,
		FromAmount:   amount,
		ToAmount:     newAmount,
	}, timestamp)
	if err != nil {
		return nil, 0, err
	}

	wal, err = u.WalletRepo.FindByUserID(ctx, parsedID)
	if err != nil {
		return nil, 0, err
	}

	newBalance := make(map[string]float32, 2)
	for _, b := range wal.Balances {
		if b.Currency == fromCurrency || b.Currency == toCurrency {
			newBalance[b.Currency] = b.Amount
		}
	}

	return newBalance, newAmount, nil
}

func (u *walletUsecase) defaultBalanceMap() map[string]float32 {
	balance := make(map[string]float32, len(u.cfg.AvailableCurrencies))
	for currency := range u.cfg.AvailableCurrencies {
		balance[currency] = 0
	}
	return balance
}

func validateUUID(id string) (uuid.UUID, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, errors.Join(ErrInvalidUserID, err)
	}
	return parsedID, nil
}
