package service

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/storage"
	"go.uber.org/zap"
)

const (
	StatusCreated = "CREATED"
	Performer     = "PERFORMER"
	Admin         = "ADMIN"
)

type EventStore interface {
	CreateEvent(ctx context.Context, event storage.Events, tickets []storage.Tickets, promos []storage.PromoCodes, early []storage.EarlyPromos, bundles []storage.BundlePromos) (int64, error)
	UpdateEvent(ctx context.Context, event storage.Events) error
	GetEventPerformerID(ctx context.Context, eventID int64) (int64, error)

	ConfirmTicketPayment(ctx context.Context, ticketID int64) error
	TransferTicket(ctx context.Context, transfer storage.TicketTransfer) error
	ConfirmTicketRefund(ctx context.Context, ticketID int64) error

	AddPromos(ctx context.Context, promos []storage.PromoCodes, early []storage.EarlyPromos, bundles []storage.BundlePromos) ([]int64, []int64, []int64, error)
	GetPromos(ctx context.Context, eventID int64, limit int64, offset int64) ([]storage.PromoCodes, []storage.EarlyPromos, []storage.BundlePromos, int64, error)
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
