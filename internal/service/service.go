package service

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/storage"
	"go.uber.org/zap"
)

type EventStore interface {
	CreateEvent(ctx context.Context, event storage.Events) (int64, error)
	UpdateEvent(ctx context.Context, event storage.Events) error
	CreateTickets(ctx context.Context, tickets []storage.Tickets) error
	GetEventPerformerID(ctx context.Context, eventID int64) (int64, error)
	GetVenueID(ctx context.Context, eventID int64) (int64, error)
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
