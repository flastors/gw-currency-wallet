package wallet

import (
	"context"
	"fmt"
	"hash/fnv"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

const NumWorkers = 8

type BalanceOperation struct {
	WalletID   uuid.UUID
	Currency   string
	Amount     float32
	IsNegative bool
	Timestamp  int64
	ResultCh   chan error
}

type UpdateWalletWorker struct {
	shardID int
	repo    WalletRepository
	ops     chan BalanceOperation
	queue   []*BalanceOperation
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewUpdateWalletWorker(shardID int, repo WalletRepository) *UpdateWalletWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &UpdateWalletWorker{
		shardID: shardID,
		repo:    repo,
		ops:     make(chan BalanceOperation, 1000), // буфер на 1000 операций
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (w *UpdateWalletWorker) dispathcer() {
	defer w.wg.Done()
	for {
		select {
		case <-w.ctx.Done():
			return
		case op, ok := <-w.ops:
			if !ok {
				return
			}
			w.mu.Lock()
			w.queue = append(w.queue, &op)
			sort.SliceStable(w.queue, func(i, j int) bool {
				return w.queue[i].Timestamp < w.queue[j].Timestamp
			})
			w.mu.Unlock()
		}
	}
}

func (w *UpdateWalletWorker) Start() {
	w.wg.Add(1)
	go w.dispathcer()
	w.wg.Add(1)
	go w.worker()
}

func (w *UpdateWalletWorker) worker() {
	defer w.wg.Done()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			if len(w.queue) == 0 {
				w.mu.Unlock()
				continue
			}
			queueLen := len(w.queue)
			if queueLen > 1 {
				queueLen = queueLen / 2
			}
			for i := 0; i < queueLen; i++ {
				op := w.queue[i]

				// Выполняем операцию БД
				err := w.repo.UpdateBalance(w.ctx, op.WalletID, op.Currency, op.Amount, op.IsNegative)

				op.ResultCh <- err
				close(op.ResultCh)
			}
			w.queue = w.queue[queueLen:]
			w.mu.Unlock()
		}
	}
}

func (w *UpdateWalletWorker) Stop(ctx context.Context) error {
	w.cancel()
	done := make(chan struct{})

	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("worker %d timeout", w.shardID)
	}
}

type ExchangeOperation struct {
	WalletID  uuid.UUID
	args      *ExchangeCurrencies
	Timestamp int64
	ResultCh  chan error
}

type ExchangeWalletWorker struct {
	shardID int
	repo    WalletRepository
	ops     chan ExchangeOperation
	queue   []*ExchangeOperation
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewExchangeWalletWorker(shardID int, repo WalletRepository) *ExchangeWalletWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &ExchangeWalletWorker{
		shardID: shardID,
		repo:    repo,
		ops:     make(chan ExchangeOperation, 1000),
		ctx:     ctx,
		cancel:  cancel,
	}
}

// todo Вынести функцию, чтобы принимала интерфейс воркера
func (w *ExchangeWalletWorker) dispathcer() {
	defer w.wg.Done()
	for {
		select {
		case <-w.ctx.Done():
			return
		case op, ok := <-w.ops:
			if !ok {
				return
			}
			w.mu.Lock()
			w.queue = append(w.queue, &op)
			sort.SliceStable(w.queue, func(i, j int) bool {
				return w.queue[i].Timestamp < w.queue[j].Timestamp
			})
			w.mu.Unlock()
		}
	}
}

func (w *ExchangeWalletWorker) Start() {
	w.wg.Add(1)
	go w.dispathcer()
	w.wg.Add(1)
	go w.worker()
}

func (w *ExchangeWalletWorker) worker() {
	defer w.wg.Done()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			if len(w.queue) == 0 {
				w.mu.Unlock()
				continue
			}
			queueLen := len(w.queue)
			if queueLen > 1 {
				queueLen = queueLen / 2
			}
			for i := 0; i < queueLen; i++ {
				op := w.queue[i]
				// Выполняем операцию БД
				err := w.repo.UpdateBalances(w.ctx, op.WalletID, op.args)

				op.ResultCh <- err
				close(op.ResultCh)
			}
			w.queue = w.queue[queueLen:]
			w.mu.Unlock()
		}
	}

}

func (w *ExchangeWalletWorker) Stop(ctx context.Context) error {
	w.cancel()
	done := make(chan struct{})

	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("worker %d timeout", w.shardID)
	}
}

type ShardedWalletService interface {
	UpdateBalance(ctx context.Context, walletID uuid.UUID, currency string, amount float32, isNegative bool, timestamp int64) error
	UpdateBalances(ctx context.Context, walletID uuid.UUID, args *ExchangeCurrencies, timestamp int64) error
}
type shardedWalletService struct {
	updateWorkers   []*UpdateWalletWorker
	exchangeWorkers []*ExchangeWalletWorker
	repo            WalletRepository
	mu              sync.RWMutex
}

func NewShardedWalletService(repo WalletRepository) *shardedWalletService {
	svc := &shardedWalletService{
		updateWorkers:   make([]*UpdateWalletWorker, NumWorkers),
		exchangeWorkers: make([]*ExchangeWalletWorker, NumWorkers),
		repo:            repo,
	}

	for i := 0; i < NumWorkers; i++ {
		svc.updateWorkers[i] = NewUpdateWalletWorker(i, repo)
		svc.updateWorkers[i].Start()
	}

	for i := 0; i < NumWorkers; i++ {
		svc.exchangeWorkers[i] = NewExchangeWalletWorker(i, repo)
		svc.exchangeWorkers[i].Start()
	}

	return svc
}

func (w *shardedWalletService) getShard(walletID uuid.UUID) int {
	h := fnv.New32a()
	h.Write(walletID[:])
	return int(h.Sum32() % NumWorkers)
}

func (s *shardedWalletService) UpdateBalance(ctx context.Context, walletID uuid.UUID, currency string, amount float32, isNegative bool, timestamp int64) error {
	worker := s.updateWorkers[s.getShard(walletID)]

	resultCh := make(chan error, 1)

	select {
	case worker.ops <- BalanceOperation{
		WalletID:   walletID,
		Currency:   currency,
		Amount:     amount,
		IsNegative: isNegative,
		Timestamp:  timestamp,
		ResultCh:   resultCh,
	}:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *shardedWalletService) UpdateBalances(ctx context.Context, walletID uuid.UUID, args *ExchangeCurrencies, timestamp int64) error {
	worker := s.exchangeWorkers[s.getShard(walletID)]
	resultCh := make(chan error, 1)

	select {
	case worker.ops <- ExchangeOperation{
		WalletID:  walletID,
		args:      args,
		Timestamp: timestamp,
		ResultCh:  resultCh,
	}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *shardedWalletService) Stop(ctx context.Context) error {
	for _, worker := range s.updateWorkers {
		worker.cancel()
	}
	for _, worker := range s.updateWorkers {
		if err := worker.Stop(ctx); err != nil {
			log.Printf("worker %d failed to stop: %v", worker.shardID, err)
		}
	}

	for _, worker := range s.exchangeWorkers {
		worker.cancel()
	}
	for _, worker := range s.exchangeWorkers {
		if err := worker.Stop(ctx); err != nil {
			log.Printf("worker %d failed to stop: %v", worker.shardID, err)
		}
	}

	return nil
}
