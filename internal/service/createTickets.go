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

func (srv *EventService) AddTicketConfig(ctx context.Context, actor domain.Performer, eventID int64, sectors []domain.TicketSector) error {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/service")
	ctx, span := tracer.Start(ctx, "EventService.AddTicketConfig")
	defer span.End()

	span.SetAttributes(
		attribute.Int64("event_id", eventID),
		attribute.Int("sectors_count", len(sectors)),
	)

	ownerID, err := srv.repo.GetEventPerformerID(ctx, eventID)
	if err != nil {
		span.RecordError(err)
		srv.log.Error("failed to get event owner", zap.Error(err))
		return err
	}

	if ownerID != actor.ID {
		srv.log.Warn("access denied: user is not the owner",
			zap.Int64("user_id", actor.ID),
			zap.Int64("owner_id", ownerID),
		)
		err := errors.New("access denied")
		span.RecordError(err)
		span.SetStatus(codes.Error, "forbidden")
		return err
	}

	venueID, err := srv.repo.GetVenueID(ctx, eventID)
	if err != nil {
		span.RecordError(err)
		srv.log.Error("failed to get venue id for ticket generation", zap.Error(err))
		return err
	}

	repoTickets := srv.conv.toRepoTickets(eventID, venueID, sectors)

	span.SetAttributes(attribute.Int("generated_tickets_count", len(repoTickets)))

	if err := srv.repo.CreateTickets(ctx, repoTickets); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to generate tickets")
		srv.log.Error("failed to generate tickets in database",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return err
	}

	return nil
}
