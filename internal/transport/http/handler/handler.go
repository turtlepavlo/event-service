package handler

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/domain"
	"go.uber.org/zap"
)

type EventService interface {
	CreateEvent(ctx context.Context, actor domain.Performer, event *domain.Event, sectors []domain.TicketSector, promos []domain.Promo, early []domain.Early, bundles []domain.Bundle) (int64, error)
	UpdateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) error
	AddPromos(ctx context.Context, actor domain.Performer, eventID int64, promos []domain.Promo, early []domain.Early, bundles []domain.Bundle) ([]int64, []int64, []int64, error)
	GetPromos(ctx context.Context, actor domain.Performer, eventID int64, limit int64, offset int64) ([]domain.Promo, []domain.Early, []domain.Bundle, int64, error)
}

type Handler struct {
	srv      EventService
	log      *zap.Logger
	reqConv  *RequestConverter
	respConv *ResponseConverter
}

func New(srv EventService, log *zap.Logger, reqConv *RequestConverter, respConv *ResponseConverter) *Handler {
	return &Handler{
		srv:      srv,
		reqConv:  reqConv,
		respConv: respConv,
		log:      log,
	}
}
