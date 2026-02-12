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

func (srv *EventService) AddPromos(ctx context.Context, actor domain.Performer, eventID int64, promos []domain.Promo, early []domain.Early, bundles []domain.Bundle) (promoIDs, earlyIDs, bundleIDs []int64, err error) {
	tracer := otel.Tracer("/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.AddPromos")
	defer span.End()

	log := telemetry.WithTrace(ctx, srv.log)
	if actor.Role != Performer && actor.Role != Admin {
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")

		log.Warn("access denied: only admins or performers can add promos",
			zap.Int64("user_id", actor.ID),
			zap.String("user_role", actor.Role),
		)
		return nil, nil, nil, err
	}

	promoCount := len(promos) + len(early) + len(bundles)
	span.SetAttributes(
		attribute.Int64("event_id", eventID),
		attribute.Int("promos_count", promoCount),
	)

	ownerID, err := srv.repo.GetEventPerformerID(ctx, eventID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to fetch event owner")
		log.Error("failed to fetch event owner", zap.Error(err))
		return nil, nil, nil, err
	}

	if ownerID != actor.ID {
		err := errors.New("access denied: you do not own this event")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		log.Warn("access denied: performer tried to add promos to alien event",
			zap.Int64("actor_id", actor.ID),
			zap.Int64("owner_id", ownerID),
		)
		return nil, nil, nil, err
	}

	for i := range promos {
		promos[i].EventID = eventID
	}
	for i := range early {
		early[i].EventID = eventID
	}
	for i := range bundles {
		bundles[i].EventID = eventID
	}

	repoPromos := srv.conv.ToStoragePromos(promos)
	repoEarly := srv.conv.ToStorageEarly(early)
	repoBundles := srv.conv.ToStorageBundles(bundles)
	promoIDs, earlyIDs, bundleIDs, err = srv.repo.AddPromos(ctx, repoPromos, repoEarly, repoBundles)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to add promos")
		log.Error("failed to add promos", zap.Error(err))
		return nil, nil, nil, err
	}

	log.Info("promos added successfully",
		zap.Int64("event_id", eventID),
		zap.Int("count", promoCount),
	)

	return promoIDs, earlyIDs, bundleIDs, nil
}
