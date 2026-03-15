package postgresql

import (
	"context"
	"errors"
	"github.com/flastors/gw-currency-wallet/internal/domain/wallet"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// walletModel — GORM-модель для таблицы wallets
type walletModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;autoIncrement"`
	UserID    uuid.UUID `gorm:"type:uuid;uniqueIndex;not_null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Связь: у кошелька много балансов
	Balances []walletBalanceModel `gorm:"foreignKey:WalletID;constraint:OnDelete:CASCADE;"`
}

func (walletModel) TableName() string {
	return "wallets"
}

type walletBalanceModel struct {
	WalletID  uuid.UUID `gorm:"type:uuid;primaryKey"` // Часть составного PK
	Currency  string    `gorm:"size:3;primaryKey"`    // Часть составного PK (USD, EUR...)
	Amount    float32   `gorm:"type:numeric(19,2);not null"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (walletBalanceModel) TableName() string {
	return "wallet_balances"
}

// walletRepository реализует domain/wallet.WalletRepository
type walletRepository struct {
	db     *gorm.DB
	logger *logging.Logger
}

func NewRepository(db *gorm.DB, logger *logging.Logger) *walletRepository {
	return &walletRepository{db: db, logger: logger}
}

// FindByID ищет кошелек по ID. Если не найден, возвращает ошибку wallet.ErrWalletNotFound.
func (r *walletRepository) FindByID(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error) {
	r.logger.DebugWithReqID(ctx, "Finding wallet by ID", "wallet_id", walletID)
	var model walletModel
	if err := r.db.WithContext(ctx).Preload("Balances").Find(&model, walletID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, wallet.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet.Wallet{
		ID:     model.ID,
		UserID: model.UserID,
		Balances: func() []*wallet.WalletBalance {
			balances := make([]*wallet.WalletBalance, 0, len(model.Balances))
			for _, b := range model.Balances {
				balances = append(balances, &wallet.WalletBalance{
					WalletID:  b.WalletID,
					Currency:  b.Currency,
					Amount:    b.Amount,
					UpdatedAt: b.UpdatedAt,
				})
			}
			return balances
		}(),
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

// FindByUserID ищет кошелек по user_id. Если не найден, создает новый кошелек для этого пользователя.
func (r *walletRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*wallet.Wallet, error) {
	r.logger.DebugWithReqID(ctx, "walletRepository.FindByUserID called", "user_id", userID)
	var model walletModel
	model.UserID = userID
	if err := r.db.WithContext(ctx).Preload("Balances").First(&model, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.DebugWithReqID(ctx, "Creating new wallet for user", "user_id", userID)
			if createErr := r.db.WithContext(ctx).Create(&model).Error; createErr != nil {
				return nil, createErr
			}
			if firstErr := r.db.WithContext(ctx).First(&model, "user_id = ?", userID).Error; firstErr != nil {
				return nil, firstErr
			}
			return &wallet.Wallet{
				ID:        model.ID,
				UserID:    model.UserID,
				CreatedAt: model.CreatedAt,
				UpdatedAt: model.UpdatedAt,
			}, nil
		}
		return nil, err
	}
	return &wallet.Wallet{
		ID:     model.ID,
		UserID: model.UserID,
		Balances: func() []*wallet.WalletBalance {
			balances := make([]*wallet.WalletBalance, 0, len(model.Balances))
			for _, b := range model.Balances {
				balances = append(balances, &wallet.WalletBalance{
					WalletID:  b.WalletID,
					Currency:  b.Currency,
					Amount:    b.Amount,
					UpdatedAt: b.UpdatedAt,
				})
			}
			return balances
		}(),
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

// UpdateBalance обновляет баланс для данного user_id и валюты. Если isNegative=true, то баланс уменьшается на amount, иначе увеличивается. Если кошелек не найден, возвращает wallet.ErrWalletNotFound.
func (r *walletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, currency string, amount float32, isNegative bool) error {
	r.logger.DebugWithReqID(ctx, "walletRepository.UpdateBalance called", "wallet_id", walletID, "currency", currency, "amount", amount, "is_negative", isNegative)
	operand := "+"
	if isNegative {
		operand = "-"
	}

	// 1. Начинаем транзакцию
	tx := r.db.Begin().WithContext(ctx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 2. Находим кошелек (для блокировки строки, если нужно, или просто проверки)
	var model walletModel
	if err := tx.Where("id = ?", walletID).First(&model).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return wallet.ErrWalletNotFound
		}
		return err
	}

	// 3. Обновляем баланс (Raw SQL для надежности инкремента)
	err := tx.Exec(`
        INSERT INTO wallet_balances (wallet_id, currency, amount, updated_at)
        VALUES (?, ?, ?, NOW())
        ON CONFLICT (wallet_id, currency) 
        DO UPDATE SET 
            amount = wallet_balances.amount `+operand+` EXCLUDED.amount,
            updated_at = NOW()
    `, model.ID, strings.ToUpper(currency), amount).Error

	if err != nil {
		tx.Rollback()
		return err
	}

	// 4. Коммитим
	return tx.Commit().Error
}

// UpdateBalances обновляет балансы для данного wallet_id, уменьшая баланс from_currency на from_amount и увеличивая баланс to_currency на to_amount. Если кошелек не найден, возвращает wallet.ErrWalletNotFound.
func (r *walletRepository) UpdateBalances(ctx context.Context, walletID uuid.UUID, arg *wallet.ExchangeCurrencies) error {
	r.logger.DebugWithReqID(ctx, "walletRepository.UpdateBalances called", "user_id", walletID, "from_currency", arg.FromCurrency, "to_currency", arg.ToCurrency, "from_amount", arg.FromAmount, "to_amount", arg.ToAmount)
	// 1. Начинаем транзакцию
	tx := r.db.Begin().WithContext(ctx)
	defer func() {
		if rec := recover(); rec != nil {
			r.logger.WarnWithReqID(ctx, "Panic recovered in UpdateBalances, rolling back transaction", "error", rec)
			tx.Rollback()
		}
	}()

	// 2. Находим кошелек (для блокировки строки, если нужно, или просто проверки)
	var model walletModel
	if err := tx.Where("id = ?", walletID).First(&model).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return wallet.ErrWalletNotFound
		}
		return err
	}

	// 3. Уменьшаем баланс (Raw SQL для надежности инкремента)
	err := tx.Exec(`
        INSERT INTO wallet_balances (wallet_id, currency, amount, updated_at)
        VALUES (?, ?, ?, NOW())
        ON CONFLICT (wallet_id, currency) 
        DO UPDATE SET 
            amount = wallet_balances.amount - EXCLUDED.amount,
            updated_at = NOW()
    `, model.ID, strings.ToUpper(arg.FromCurrency), arg.FromAmount).Error

	if err != nil {
		tx.Rollback()
		return err
	}

	// 4. Увеличиваем баланс (Raw SQL для надежности инкремента)
	err = tx.Exec(`
        INSERT INTO wallet_balances (wallet_id, currency, amount, updated_at)
        VALUES (?, ?, ?, NOW())
        ON CONFLICT (wallet_id, currency) 
        DO UPDATE SET 
            amount = wallet_balances.amount + EXCLUDED.amount,
            updated_at = NOW()
    `, model.ID, strings.ToUpper(arg.ToCurrency), arg.ToAmount).Error

	if err != nil {
		tx.Rollback()
		return err
	}

	// 5. Коммитим
	return tx.Commit().Error
}
