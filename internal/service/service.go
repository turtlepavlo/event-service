package service

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/storage"
	"go.uber.org/zap"
)

const (
	StatusCreated = "CREATED"
	Performer     = "PERFORMER"
)

type EventStore interface {
	CreateEvent(ctx context.Context, event storage.Events, tickets []storage.Tickets, promos []storage.PromoCodes) (int64, error)
	UpdateEvent(ctx context.Context, event storage.Events) error
	GetEventPerformerID(ctx context.Context, eventID int64) (int64, error)

	ConfirmTicketPayment(ctx context.Context, ticketID int64) error
	TransferTicket(ctx context.Context, transfer domain.TicketTransfer) error
	ConfirmTicketRefund(ctx context.Context, ticketID int64) error

	AddPromoCodes(ctx context.Context, promos []storage.PromoCodes) ([]int64, error)
	GetPromoCodes(ctx context.Context, filter domain.PromoFilter) ([]storage.PromoCodes, int64, error)
}
type EventService struct {
	repo EventStore
	log  *zap.Logger
	conv converte
}

func NewEventService(repo EventStore, log *zap.Logger) *EventService {
	return &EventService{
		repo: repo,
		log:  log,
		conv: converte{},
	}
}
