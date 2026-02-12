package storage

import (
	"context"
	"errors"

	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const StatusCreated = "CREATED"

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

func (repo *Repository) CreateEvent(ctx context.Context, event Events, tickets []Tickets, promos []PromoCodes, early []EarlyPromos, bundles []BundlePromos) (int64, error) {
	const op = "Repository.CreateEventWithTicketsAndPromos"
	tracer := otel.Tracer("internal/repository")

	promoCount := len(promos) + len(early) + len(bundles)
	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "TX_INSERT_FULL_EVENT"),
			attribute.String("event_name", event.Name),
			attribute.Int("tickets_count", len(tickets)),
			attribute.Int("promos_count", promoCount),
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

		if len(tickets) > 0 {
			if err := tx.WithContext(ctx).CreateInBatches(&tickets, 1000).Error; err != nil {
				return err
			}
		}
		if len(promos) > 0 {
			for i := range promos {
				promos[i].EventID = eventID
			}
			if err := tx.WithContext(ctx).CreateInBatches(&promos, 100).Error; err != nil {
				return err
			}
		}
		if len(early) > 0 {
			for i := range early {
				early[i].EventID = eventID
			}
			if err := tx.WithContext(ctx).CreateInBatches(&early, 100).Error; err != nil {
				return err
			}
		}
		if len(bundles) > 0 {
			for i := range bundles {
				bundles[i].EventID = eventID
			}
			if err := tx.WithContext(ctx).CreateInBatches(&bundles, 100).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "transaction failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to create event with tickets and promos",
			zap.String("event_name", event.Name),
			zap.Error(err),
		)
		return 0, err
	}

	span.SetAttributes(attribute.Int64("event_id", eventID))
	telemetry.WithTrace(ctx, repo.log).Info("event created successfully",
		zap.Int64("event_id", eventID),
		zap.Int("tickets_count", len(tickets)),
		zap.Int("promos_count", promoCount),
	)

	return eventID, nil
}

func (repo *Repository) UpdateEvent(ctx context.Context, event Events) error {
	const op = "Repository.UpdateEvent"
	tracer := otel.Tracer("internal/repository")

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

func (r *Repository) ConfirmTicketPayment(ctx context.Context, ticketID int64) error {
	const op = "storage.postgres.ConfirmTicketPayment"
	log := r.log.With(zap.String("op", op), zap.Int64("ticket_id", ticketID))

	result := r.db.WithContext(ctx).
		Model(&Tickets{}).
		Where("id = ? AND status = ?", ticketID, StatusCreated).
		Update("status", "sold")

	if result.Error != nil {
		log.Error("database error during status update", zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Warn("no rows updated: ticket already processed or not found")
		return errors.New("no rows affected")
	}

	log.Debug("database: ticket status successfully updated to sold")
	return nil
}

func (repo *Repository) GetEventPerformerID(ctx context.Context, eventID int64) (int64, error) {
	const op = "Repository.GetEventPerformerID"
	tracer := otel.Tracer("internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "SELECT"),
			attribute.Int64("event_id", eventID),
		),
	)
	defer span.End()

	log := telemetry.WithTrace(ctx, repo.log).With(
		zap.String("op", op),
		zap.Int64("event_id", eventID),
	)

	var rrow row

	tx := repo.db.WithContext(ctx).
		Model(&Events{}).
		Select(`"performer_id"`).
		Where("id = ?", eventID).
		Scan(&rrow)

	if tx.Error != nil {
		span.RecordError(tx.Error)
		span.SetStatus(codes.Error, "select failed")
		log.Error("failed to get event performer id", zap.Error(tx.Error))
		return 0, tx.Error
	}

	if tx.RowsAffected == 0 {
		log.Debug("event performer id not found (empty result)")
		return 0, nil
	}

	span.SetAttributes(attribute.Int64("performer_id", rrow.PerformerID))
	log.Debug("event performer id fetched", zap.Int64("performer_id", rrow.PerformerID))

	return rrow.PerformerID, nil
}

func (repo *Repository) TransferTicket(ctx context.Context, transfer TicketTransfer) error {
	const op = "Repository.TransferTicket"
	tracer := otel.Tracer("internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "UPDATE"),
			attribute.Int64("ticket_id", transfer.TicketID),
			attribute.Int64("from_user_id", transfer.FromUserID),
			attribute.Int64("to_user_id", transfer.ToUserID),
		),
	)
	defer span.End()

	log := telemetry.WithTrace(ctx, repo.log).With(
		zap.String("op", op),
		zap.Int64("ticket_id", transfer.TicketID),
		zap.Int64("from_user_id", transfer.FromUserID),
		zap.Int64("to_user_id", transfer.ToUserID),
	)

	result := repo.db.WithContext(ctx).
		Model(&Tickets{}).
		Where("id = ? AND user_id = ?", transfer.TicketID, transfer.FromUserID).
		Update("user_id", transfer.ToUserID)
	if result.Error != nil {
		span.RecordError(result.Error)
		span.SetStatus(codes.Error, "update failed")
		log.Error("failed to transfer ticket owner", zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		log.Warn("no rows updated: ticket not found or owner mismatch (skip)")
		span.SetStatus(codes.Ok, "skipped: no rows affected")
		span.SetAttributes(
			attribute.Bool("skipped", true),
			attribute.String("skip_reason", "no_rows_affected"),
		)
		return nil
	}

	log.Info("ticket owner transferred")
	span.SetAttributes(attribute.Int64("db.rows_affected", result.RowsAffected))

	return nil
}

func (r *Repository) ConfirmTicketRefund(ctx context.Context, ticketID int64) error {
	const op = "storage.postgres.ConfirmTicketRefund"
	tracer := otel.Tracer("internal/repository")
	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "UPDATE"),
			attribute.Int64("ticket_id", ticketID),
		),
	)
	defer span.End()

	log := telemetry.WithTrace(ctx, r.log).With(
		zap.String("op", op),
		zap.Int64("ticket_id", ticketID),
	)

	result := r.db.WithContext(ctx).
		Model(&Tickets{}).
		Where("id = ? AND (status <> ? OR user_id <> ?)", ticketID, StatusCreated, 0).
		Updates(map[string]interface{}{
			"status":  StatusCreated,
			"user_id": 0,
		})

	if result.Error != nil {
		span.RecordError(result.Error)
		span.SetStatus(codes.Error, "update failed")
		log.Error("database error during refund reset update", zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		var ticket Tickets
		err := r.db.WithContext(ctx).
			Select("id", "status", "user_id").
			First(&ticket, ticketID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				log.Warn("ticket not found for refund confirmation")
				span.SetStatus(codes.Error, "ticket not found")
				return errors.New("ticket not found")
			}

			log.Error("failed to verify ticket state after no rows affected", zap.Error(err))
			span.RecordError(err)
			span.SetStatus(codes.Error, "verification failed")
			return err
		}

		if ticket.Status == StatusCreated && ticket.UserID == 0 {
			log.Debug("ticket already reset (idempotent refund confirmation)")
			span.SetStatus(codes.Ok, "already reset")
			return nil
		}

		log.Warn("no rows affected: unexpected ticket state")
		span.SetStatus(codes.Error, "no rows affected")
		return errors.New("no rows affected")
	}

	log.Info("ticket reset after refund", zap.Int64("rows_affected", result.RowsAffected))
	span.SetAttributes(attribute.Int64("db.rows_affected", result.RowsAffected))
	return nil
}

func (repo *Repository) AddPromos(ctx context.Context, promos []PromoCodes, early []EarlyPromos, bundles []BundlePromos) ([]int64, []int64, []int64, error) {
	const op = "Repository.AddPromos"
	tracer := otel.Tracer("internal/repository")

	promoCount := len(promos) + len(early) + len(bundles)
	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "INSERT_BATCH"),
			attribute.Int("count", promoCount),
		),
	)
	defer span.End()

	if promoCount == 0 {
		return nil, nil, nil, nil
	}

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tx = tx.Session(&gorm.Session{SkipDefaultTransaction: true})
		if len(promos) > 0 {
			if err := tx.WithContext(ctx).CreateInBatches(&promos, 100).Error; err != nil {
				return err
			}
		}
		if len(early) > 0 {
			if err := tx.WithContext(ctx).CreateInBatches(&early, 100).Error; err != nil {
				return err
			}
		}
		if len(bundles) > 0 {
			if err := tx.WithContext(ctx).CreateInBatches(&bundles, 100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "insert failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to add promos", zap.Error(err))
		return nil, nil, nil, err
	}

	var promoIDs []int64
	var earlyIDs []int64
	var bundleIDs []int64
	if len(promos) > 0 {
		promoIDs = make([]int64, len(promos))
		for i := range promos {
			promoIDs[i] = promos[i].ID
		}
	}
	if len(early) > 0 {
		earlyIDs = make([]int64, len(early))
		for i := range early {
			earlyIDs[i] = early[i].ID
		}
	}
	if len(bundles) > 0 {
		bundleIDs = make([]int64, len(bundles))
		for i := range bundles {
			bundleIDs[i] = bundles[i].ID
		}
	}

	telemetry.WithTrace(ctx, repo.log).Info("promos added successfully", zap.Int("count", promoCount))
	return promoIDs, earlyIDs, bundleIDs, nil
}

func (repo *Repository) GetPromos(ctx context.Context, eventID int64, limit int64, offset int64) ([]PromoCodes, []EarlyPromos, []BundlePromos, int64, error) {
	const op = "Repository.GetPromos"
	tracer := otel.Tracer("internal/repository")

	ctx, span := tracer.Start(ctx, op,
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "SELECT"),
			attribute.Int64("filter_event_id", eventID),
		),
	)
	defer span.End()

	var promos []PromoCodes
	var early []EarlyPromos
	var bundles []BundlePromos
	var total int64

	query := repo.db.WithContext(ctx).Model(&PromoCodes{})
	if eventID != 0 {
		query = query.Where("event_id = ?", eventID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "count failed")
		return nil, nil, nil, 0, err
	}

	total += count
	err := query.
		Limit(int(limit)).
		Offset(int(offset)).
		Order("id DESC").
		Find(&promos).Error
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "select failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to get promo codes", zap.Error(err))
		return nil, nil, nil, 0, err
	}

	query = repo.db.WithContext(ctx).Model(&EarlyPromos{})
	if eventID != 0 {
		query = query.Where("event_id = ?", eventID)
	}
	if err := query.Count(&count).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "count failed")
		return nil, nil, nil, 0, err
	}
	total += count
	err = query.
		Limit(int(limit)).
		Offset(int(offset)).
		Order("id DESC").
		Find(&early).Error
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "select failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to get early promos", zap.Error(err))
		return nil, nil, nil, 0, err
	}

	query = repo.db.WithContext(ctx).Model(&BundlePromos{})
	if eventID != 0 {
		query = query.Where("event_id = ?", eventID)
	}
	if err := query.Count(&count).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "count failed")
		return nil, nil, nil, 0, err
	}
	total += count
	err = query.
		Limit(int(limit)).
		Offset(int(offset)).
		Order("id DESC").
		Find(&bundles).Error
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "select failed")
		telemetry.WithTrace(ctx, repo.log).Error("failed to get bundle promos", zap.Error(err))
		return nil, nil, nil, 0, err
	}

	span.SetAttributes(attribute.Int("result_count", len(promos)+len(early)+len(bundles)))
	return promos, early, bundles, total, nil
}
