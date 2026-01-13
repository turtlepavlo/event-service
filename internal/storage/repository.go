package storage

import (
	"context"

	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Repository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewRepository(db *gorm.DB, log *zap.Logger) *Repository {
	return &Repository{
		db:  db,
		log: log,
	}
}

func (repo *Repository) CreateEventWithTickets(ctx context.Context, event Events, tickets []Tickets) (int64, error) {
	const op = "Repository.CreateEventWithTickets"
	var tracer = otel.Tracer("event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "TX_INSERT_EVENT_AND_TICKETS"),
			attribute.String("event_name", event.Name),
			attribute.Int("tickets_count", len(tickets)),
		),
	)
	defer span.End()

	var eventID int64

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(&event).Error; err != nil {
			return err
		}
		eventID = event.ID

		for i := range tickets {
			tickets[i].EventID = eventID
			if tickets[i].VenueID == 0 {
				tickets[i].VenueID = event.VenueID
			}
		}

		if err := tx.WithContext(ctx).CreateInBatches(&tickets, 1000).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "transaction failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to create event with tickets",
			zap.String("event_name", event.Name),
			zap.Error(err),
		)
		return 0, err
	}

	span.SetAttributes(attribute.Int64("event_id", eventID))
	telemetry.WithTrace(ctx, repo.log).Info("event with tickets created successfully",
		zap.Int64("event_id", eventID),
		zap.Int("tickets_count", len(tickets)),
	)

	return eventID, nil
}

func (repo *Repository) UpdateEvent(ctx context.Context, event Events) error {
	const op = "Repository.UpdateEvent"
	var tracer = otel.Tracer("event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "UPDATE"),
			attribute.Int64("event_id", event.ID),
		),
	)
	defer span.End()

	if err := repo.db.WithContext(ctx).
		Model(&Events{ID: event.ID}).
		Updates(&event).Error; err != nil {

		span.RecordError(err)
		span.SetStatus(codes.Error, "update failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to update event",
			zap.Int64("event_id", event.ID),
			zap.Error(err),
		)
		return err
	}

	telemetry.WithTrace(ctx, repo.log).Debug("event updated successfully")
	return nil
}

func (repo *Repository) GetEventPerformerID(ctx context.Context, eventID int64) (int64, error) {
	const op = "Repository.GetEventPerformerID"
	var tracer = otel.Tracer("event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "SELECT"),
			attribute.Int64("event_id", eventID),
		),
	)
	defer span.End()

	var performerID int64
	err := repo.db.WithContext(ctx).
		Model(&Events{}).
		Select("performer_id").
		Where("id = ?", eventID).
		Scan(&performerID).Error

	if err != nil {
		span.RecordError(err)
		telemetry.WithTrace(ctx, repo.log).Error("failed to get event performer_id",
			zap.Int64("event_id", eventID),
			zap.Error(err),
		)
		return 0, err
	}

	return performerID, nil
}
