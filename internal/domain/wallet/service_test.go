package wallet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUpdateBalanceDepositSuccessfully(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, "USD", float32(100), false).Return(nil).Once()

	err := service.UpdateBalance(context.Background(), walletID, "USD", 100, false, time.Now().Unix())

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceWithdrawSuccessfully(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, "USD", float32(50), true).Return(nil).Once()

	err := service.UpdateBalance(context.Background(), walletID, "USD", 50, true, time.Now().Unix())

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceReturnsInsufficientFundsWhenRepositoryReturnsIt(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, "USD", float32(50), true).Return(ErrInsufficientFunds).Once()

	err := service.UpdateBalance(context.Background(), walletID, "USD", 50, true, time.Now().Unix())

	assert.ErrorIs(t, err, ErrInsufficientFunds)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceReturnsWalletNotFoundWhenRepositoryReturnsIt(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, "USD", float32(50), true).Return(ErrWalletNotFound).Once()

	err := service.UpdateBalance(context.Background(), walletID, "USD", 50, true, time.Now().Unix())

	assert.ErrorIs(t, err, ErrWalletNotFound)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceReturnsRepositoryError(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()
	repoErr := errors.New("repository error")
	repo.On("UpdateBalance", mock.Anything, walletID, "USD", float32(100), false).Return(repoErr).Once()

	err := service.UpdateBalance(context.Background(), walletID, "USD", 100, false, time.Now().Unix())

	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceFailsWhenContextIsCancelled(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = service.Stop(ctx)
	})

	walletID := uuid.New()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := service.UpdateBalance(ctx, walletID, "USD", 100, false, time.Now().Unix())

	assert.ErrorIs(t, err, context.Canceled)
}

func TestStopServiceSuccessfully(t *testing.T) {
	repo := new(walletRepoMock)
	service := NewShardedWalletService(repo)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := service.Stop(ctx)

	assert.NoError(t, err)
}
