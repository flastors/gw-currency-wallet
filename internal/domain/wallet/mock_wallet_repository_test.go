package wallet

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type walletRepoMock struct {
	mock.Mock
}

func (m *walletRepoMock) FindByID(ctx context.Context, walletID uuid.UUID) (*Wallet, error) {
	args := m.Called(ctx, walletID)
	wal, _ := args.Get(0).(*Wallet)
	return wal, args.Error(1)
}

func (m *walletRepoMock) FindByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	args := m.Called(ctx, userID)
	wal, _ := args.Get(0).(*Wallet)
	return wal, args.Error(1)
}

func (m *walletRepoMock) UpdateBalance(ctx context.Context, walletID uuid.UUID, currency string, amount float32, isNegative bool) error {
	args := m.Called(ctx, walletID, currency, amount, isNegative)
	return args.Error(0)
}

func (m *walletRepoMock) UpdateBalances(ctx context.Context, walletID uuid.UUID, arg *ExchangeCurrencies) error {
	args := m.Called(ctx, walletID, arg)
	return args.Error(0)
}
