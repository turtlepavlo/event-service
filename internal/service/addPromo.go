package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

func (srv *EventService) AddPromoCodes(ctx context.Context, actor domain.Performer, promos []domain.PromoCode) ([]int64, error) {
	tracer := otel.Tracer("/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.AddPromoCodes")
	defer span.End()

	log := telemetry.WithTrace(ctx, srv.log)

	if actor.Role != Performer {
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")

		log.Warn("access denied: only performers can add promo codes",
			zap.Int64("user_id", actor.ID),
			zap.String("user_role", actor.Role),
		)
		return nil, err
	}

	eventID := promos[0].EventID
	span.SetAttributes(
		attribute.Int64("event_id", eventID),
		attribute.Int("promos_count", len(promos)),
	)

	ownerID, err := srv.repo.GetEventPerformerID(ctx, eventID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to fetch event owner")
		log.Error("failed to fetch event owner", zap.Error(err))
		return nil, fmt.Errorf("failed to verify event ownership: %w", err)
	}

	if ownerID != actor.ID {
		err := errors.New("access denied: you do not own this event")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied: performer tried to add promos to alien event",
			zap.Int64("actor_id", actor.ID),
			zap.Int64("owner_id", ownerID),
		)
		return nil, err
	}

	repoPromos := srv.conv.ToStoragePromoCodes(promos)
	ids, err := srv.repo.AddPromoCodes(ctx, repoPromos)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to add promo codes")
		log.Error("failed to add promo codes", zap.Error(err))
		return nil, err
	}

	log.Info("promo codes added successfully",
		zap.Int64("event_id", eventID),
		zap.Int("count", len(ids)),
	)

	return ids, nil
}
