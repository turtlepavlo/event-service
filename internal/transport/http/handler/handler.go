package handler

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/domain"
	"go.uber.org/zap"
)

type EventService interface {
	CreateEvent(ctx context.Context, actor domain.Performer, event *domain.Event, sectors []domain.TicketSector, promos domain.PromoSet) (int64, error)
	UpdateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) error
	AddPromos(ctx context.Context, actor domain.Performer, promos domain.PromoSet) (domain.PromoIDs, error)
	GetPromos(ctx context.Context, actor domain.Performer, filter domain.PromoFilter) (domain.PromoSet, int64, error)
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
