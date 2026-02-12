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

func (srv *EventService) GetPromos(ctx context.Context, actor domain.Performer, eventID int64, limit int64, offset int64) ([]domain.Promo, []domain.Early, []domain.Bundle, int64, error) {
	tracer := otel.Tracer("event-service/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.GetPromos")
	defer span.End()

	log := telemetry.WithTrace(ctx, srv.log)
	if actor.Role != Performer && actor.Role != Admin {
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied", zap.Int64("user_id", actor.ID))
		return nil, nil, nil, 0, err
	}

	span.SetAttributes(
		attribute.Int64("filter_event_id", eventID),
		attribute.Int64("limit", limit),
		attribute.Int64("offset", offset),
	)

	ownerID, err := srv.repo.GetEventPerformerID(ctx, eventID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to fetch event owner")
		log.Error("failed to verify ownership", zap.Error(err))
		return nil, nil, nil, 0, err
	}

	if ownerID != actor.ID {
		err := errors.New("access denied: not your event")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied: attempt to view promos of alien event",
			zap.Int64("actor_id", actor.ID),
			zap.Int64("event_id", eventID),
		)
		return nil, nil, nil, 0, err
	}

	storagePromos, storageEarly, storageBundles, total, err := srv.repo.GetPromos(ctx, eventID, limit, offset)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get promos")
		log.Error("failed to get promos", zap.Error(err))
		return nil, nil, nil, 0, err
	}

	span.SetAttributes(attribute.Int("result_count", len(storagePromos)+len(storageEarly)+len(storageBundles)))
	log.Debug("promos fetched", zap.Int("count", len(storagePromos)+len(storageEarly)+len(storageBundles)))

	return srv.conv.ToDomainPromos(storagePromos), srv.conv.ToDomainEarly(storageEarly), srv.conv.ToDomainBundles(storageBundles), total, nil
}
