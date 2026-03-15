package wallet

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	ID        uuid.UUID        `json:"id"`
	UserID    uuid.UUID        `json:"user_id"`
	Balances  []*WalletBalance `json:"balances"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type WalletBalance struct {
	WalletID  uuid.UUID `json:"wallet_id"`
	Currency  string    `json:"currency"`
	Amount    float32   `json:"amount"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ExchangeCurrencies struct {
	FromCurrency string  `json:"from_currency"`
	ToCurrency   string  `json:"to_currency"`
	FromAmount   float32 `json:"from_amount"`
	ToAmount     float32 `json:"to_amount"`
}
