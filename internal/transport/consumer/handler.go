package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.uber.org/zap"
)

func (c *Consumer) Start(ctx context.Context) {
	c.logger.Info("kafka consumer started", zap.String("topic", c.reader.Config().Topic))

	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
				c.logger.Info("kafka consumer stopped")
				return
			}
			c.logger.Error("failed to fetch message from kafka", zap.Error(err))

			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
				continue
			}
		}

		if err := c.handleMessage(ctx, m.Value); err != nil {
			c.logger.Error("failed to process message",
				zap.Error(err),
				zap.String("key", string(m.Key)),
				zap.Int64("offset", m.Offset),
			)

			time.Sleep(time.Second)
			continue
		}

		if err := c.reader.CommitMessages(ctx, m); err != nil {
			c.logger.Error("failed to commit message", zap.Error(err))
		}
	}
}

func (c *Consumer) handleMessage(ctx context.Context, value []byte) error {
	var event PaymentConfirmedEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}

	if event.Status != "succeeded" {
		c.logger.Debug("skipping payment event",
			zap.String("status", event.Status),
			zap.String("order_id", event.OrderID),
		)
		return nil
	}

	ticketID, err := strconv.ParseInt(event.OrderID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid ticket id format '%s': %w", event.OrderID, err)
	}

	log := telemetry.WithTrace(ctx, c.logger)

	log.Info("processing payment confirmation",
		zap.Int64("ticket_id", ticketID),
		zap.String("payment_id", event.PaymentID),
		zap.Int64("amount", event.Amount),
	)

	if err := c.service.ConfirmTicketPayment(ctx, ticketID); err != nil {
		return err
	}

	return nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
