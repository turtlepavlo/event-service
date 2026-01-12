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

func (repo *Repository) CreateEvent(ctx context.Context, event Events) (int64, error) {
	const op = "Repository.CreateEvent"
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "INSERT"),
			attribute.String("event_name", event.Name),
		),
	)
	defer span.End()

	if err := repo.db.WithContext(ctx).Create(&event).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "insert failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to create event",
			zap.String("event_name", event.Name),
			zap.Error(err),
		)
		return 0, err
	}

	span.SetAttributes(attribute.Int64("event_id", event.ID))
	telemetry.WithTrace(ctx, repo.log).Debug("event created successfully",
		zap.Int64("event_id", event.ID),
	)

	return event.ID, nil
}

func (repo *Repository) UpdateEvent(ctx context.Context, event Events) error {
	const op = "Repository.UpdateEvent"
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "UPDATE"),
			attribute.Int64("event_id", event.ID),
		),
	)
	defer span.End()

	if err := repo.db.WithContext(ctx).Model(&Events{ID: event.ID}).Updates(&event).Error; err != nil {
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

func (repo *Repository) CreateTickets(ctx context.Context, tickets []Tickets) error {
	const op = "Repository.CreateTickets"
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "INSERT_BATCH"),
			attribute.Int("tickets_count", len(tickets)),
		),
	)
	defer span.End()

	if len(tickets) == 0 {
		return nil
	}

	if err := repo.db.WithContext(ctx).CreateInBatches(&tickets, 1000).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "bulk insert failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to bulk insert tickets",
			zap.Int("count", len(tickets)),
			zap.Error(err),
		)
		return err
	}

	telemetry.WithTrace(ctx, repo.log).Info("tickets inserted successfully",
		zap.Int64("event_id", tickets[0].EventID),
		zap.Int("count", len(tickets)),
	)

	return nil
}

func (repo *Repository) GetEventPerformerID(ctx context.Context, eventID int64) (int64, error) {
	const op = "Repository.GetEventPerformerID"
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/repository")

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

func (repo *Repository) GetVenueID(ctx context.Context, eventID int64) (int64, error) {
	var venueID int64
	err := repo.db.WithContext(ctx).
		Model(&Events{}).
		Select("venue_id").
		Where("id = ?", eventID).
		Scan(&venueID).Error
	return venueID, err
}
