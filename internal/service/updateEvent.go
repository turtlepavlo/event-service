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

func (srv *EventService) UpdateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) error {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.UpdateEvent")
	defer span.End()

	span.SetAttributes(attribute.Int64("event_id", event.ID))

	ownerID, err := srv.repo.GetEventPerformerID(ctx, event.ID)
	if err != nil {
		span.RecordError(err)
		telemetry.WithTrace(ctx, srv.log).Error("failed to get event owner", zap.Error(err))
		return err
	}

	if ownerID != actor.ID {
		srv.log.Warn("access denied: user is not the owner",
			zap.Int64("user_id", actor.ID),
			zap.Int64("owner_id", ownerID),
			zap.Int64("event_id", event.ID),
		)
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		return err
	}

	repoEvent := srv.conv.toRepoEventModel(event)

	if err := srv.repo.UpdateEvent(ctx, repoEvent); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to update event")
		telemetry.WithTrace(ctx, srv.log).Error("failed to update event", zap.Error(err))
		return err
	}

	telemetry.WithTrace(ctx, srv.log).Info("event updated successfully", zap.Int64("event_id", event.ID))

	return nil
}
