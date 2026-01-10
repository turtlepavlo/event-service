package handler

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/domain"
	"go.uber.org/zap"
)

type EventService interface {
	CreateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) (int64, error)
	UpdateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) error
	AddTicketConfig(ctx context.Context, actor domain.Performer, eventID int64, sectors []domain.TicketSector) error
}

type Handler struct {
	srv  EventService
	log  *zap.Logger
	conv *Converter
}

func New(srv EventService, log *zap.Logger, conv *Converter) *Handler {
	return &Handler{
		srv:  srv,
		conv: conv,
		log:  log,
	}
}
