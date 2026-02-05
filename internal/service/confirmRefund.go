package service

import (
	"context"

	"go.uber.org/zap"
)

func (s *EventService) ConfirmTicketRefund(ctx context.Context, ticketID int64) error {
	const op = "service.EventService.ConfirmTicketRefund"
	log := s.log.With(zap.String("op", op), zap.Int64("ticket_id", ticketID))

	log.Info("processing ticket refund confirmation")
	if err := s.repo.ConfirmTicketRefund(ctx, ticketID); err != nil {
		log.Error("ConfirmTicketRefund failed", zap.Error(err))
		return err
	}

	log.Info("ticket refund confirmed: reset to CREATED and user_id=0")
	return nil
}
