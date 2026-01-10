package handler

import (
	"encoding/json"
	"net/http"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"github.com/turtlepavlo/event-service/internal/transport/http/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

// AddTickets godoc
// @Summary      Add ticket configurations (sectors)
// @Description  Creates sectors for an event. After creation, Debezium streams an event to Kafka for automatic ticket generation.
// @Tags         tickets
// @Accept       json
// @Produce      json
// @Param        request body handler.CreateTicketConfigsRequest true "Sectors configuration data"
// @Success      201 "Created"
// @Failure      400 {string} string "Bad Request"
// @Failure      401 {string} string "Unauthorized"
// @Failure      500 {string} string "Internal Server Error"
// @Security     ApiKeyAuth
// @Router       /events/tickets [post]
func (hand *Handler) AddTickets(write http.ResponseWriter, req *http.Request) {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/transport/http/handler")
	ctx, span := tracer.Start(req.Context(), "Handler.AddTickets")
	defer span.End()

	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		hand.log.Error("performer context missing", telemetry.TraceFields(ctx)...)
		write.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request CreateTicketConfigsRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		span.RecordError(err)
		hand.log.Warn("failed to decode tickets request",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		write.WriteHeader(http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.Int64("event.id", request.EventID),
		attribute.Int("configs.count", len(request.Configs)),
	)

	sectors := hand.conv.ToDomainTicketSectors(request.Configs)

	if err := hand.srv.AddTicketConfig(ctx, actor, request.EventID, sectors); err != nil {
		span.SetStatus(codes.Error, "failed to add ticket configurations")
		write.WriteHeader(http.StatusInternalServerError)
		return
	}

	hand.log.Info("ticket configurations added",
		append([]zap.Field{
			zap.Int64("event_id", request.EventID),
			zap.Int("sectors_added", len(sectors)),
		}, telemetry.TraceFields(ctx)...)...,
	)

	write.WriteHeader(http.StatusCreated)
}
