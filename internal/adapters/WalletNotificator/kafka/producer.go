package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/flastors/gw-currency-wallet/internal/config"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"github.com/flastors/gw-currency-wallet/pkg/models"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type NotificationPayload struct {
	WalletID string `json:"wallet_id"`
	Amount   string `json:"amount"`
}

type WalletNotificator struct {
	writer     *kafka.Writer
	msgChan    chan models.Notification
	closeCh    chan struct{}
	closeErrCh chan error
	once       sync.Once
	cfg        config.WalletNotificatorConfig
	logger     *logging.Logger
}

func NewWalletNotificator(ctx context.Context, cfg config.WalletNotificatorConfig, logger *logging.Logger) *WalletNotificator {
	kafkaWriter := &kafka.Writer{
		Addr:     kafka.TCP(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)),
		Topic:    cfg.Topic,
		Balancer: &kafka.LeastBytes{},
	}
	wn := &WalletNotificator{
		writer:     kafkaWriter,
		msgChan:    make(chan models.Notification),
		closeCh:    make(chan struct{}),
		closeErrCh: make(chan error),
		cfg:        cfg,
		logger:     logger,
	}
	go wn.start(ctx)
	return wn
}

func (n *WalletNotificator) start(ctx context.Context) {
	defer func() {
		n.closeErrCh <- n.writer.Close()
	}()

	for {
		select {
		case <-n.closeCh:
			return
		case message := <-n.msgChan:
			go func() {
				data, err := json.Marshal(message)
				if err != nil {
					n.logger.Error(ctx, "Error marshaling message:", err)
					return
				}

				err = n.writer.WriteMessages(context.TODO(), kafka.Message{
					Key:   []byte(message.ID),
					Value: data,
				})

				if err != nil {
					n.logger.Error(ctx, "Error writing message to Kafka:", err)
					return
				}

				n.logger.Info(ctx, "Produced message:", "message id", message.ID)
			}()
		}
	}
}

func (n *WalletNotificator) Send(walletID string, amount float32) {
	defer func() {
		if r := recover(); r != nil {
			n.logger.Error(context.Background(), "Panic in WalletNotificator.Send method:", fmt.Errorf("%v", r))
		}
	}()
	payload := NotificationPayload{
		WalletID: walletID,
		Amount:   fmt.Sprintf("%.2f", amount),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		n.logger.Error(context.Background(), "Error marshaling notification payload:", err)
		return
	}
	message := models.Notification{
		ID:        uuid.New().String(),
		Data:      string(data),
		Timestamp: time.Now(),
	}
	n.msgChan <- message
}

func (n *WalletNotificator) Close() error {
	var err error
	n.once.Do(func() {
		n.closeCh <- struct{}{}
		close(n.closeCh)
		close(n.msgChan)
		err = <-n.closeErrCh
		close(n.closeErrCh)
	})
	return err
}
