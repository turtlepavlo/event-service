package service

import (
	"context"
	"errors"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

func (srv *EventService) GetPromoCodes(ctx context.Context, actor domain.Performer, filter domain.PromoFilter) ([]domain.PromoCode, int64, error) {
	tracer := otel.Tracer("event-service/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.GetPromoCodes")
	defer span.End()

	log := telemetry.WithTrace(ctx, srv.log)

	if actor.Role != Performer {
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied", zap.Int64("user_id", actor.ID))
		return nil, 0, err
	}

	span.SetAttributes(
		attribute.Int64("filter_event_id", filter.EventID),
		attribute.Int64("limit", filter.Limit),
		attribute.Int64("offset", filter.Offset),
	)

	ownerID, err := srv.repo.GetEventPerformerID(ctx, filter.EventID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to fetch event owner")
		log.Error("failed to verify ownership", zap.Error(err))
		return nil, 0, err
	}

	if ownerID != actor.ID {
		err := errors.New("access denied: not your event")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied: attempt to view promos of alien event",
			zap.Int64("actor_id", actor.ID),
			zap.Int64("event_id", filter.EventID),
		)
		return nil, 0, err
	}

	storagePromos, total, err := srv.repo.GetPromoCodes(ctx, filter)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get promo codes")
		log.Error("failed to get promo codes", zap.Error(err))
		return nil, 0, err
	}

	span.SetAttributes(attribute.Int("result_count", len(storagePromos)))
	log.Debug("promo codes fetched", zap.Int("count", len(storagePromos)))

	return srv.conv.ToDomainPromoCodes(storagePromos), total, nil
}
