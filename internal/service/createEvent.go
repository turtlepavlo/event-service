package service

import (
	"context"
	"errors"
	"time"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

const performer = "performer"

func (srv *EventService) CreateEvent(ctx context.Context, actor domain.Performer, event *domain.Event) (int64, error) {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.CreateEvent")
	defer span.End()

	if actor.Role != performer {
		srv.log.Warn("access denied: only performers can create events",
			zap.Int64("user_id", actor.ID),
			zap.String("user_role", actor.Role),
		)
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		return 0, err
	}

	event.PerformerID = actor.ID
	if event.DateStart.Before(time.Now()) {
		return 0, errors.New("event date cannot be in the past")
	}

	span.SetAttributes(
		attribute.String("event_name", event.Name),
		attribute.Int64("performer_id", event.PerformerID),
	)

	repoEvent := srv.conv.toRepoEventModel(event)

	id, err := srv.repo.CreateEvent(ctx, repoEvent)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create event")
		srv.log.Error("failed to create event",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return 0, err
	}

	span.SetAttributes(attribute.Int64("event_id", id))
	return id, nil
}
