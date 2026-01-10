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

// UpdateEvent godoc
// @Summary      Update event details
// @Description  Updates an existing event. Restricted to users with the 'admin' role.
// @Tags         events
// @Accept       json
// @Produce      json
// @Param        request body handler.UpdateEventRequest true "Event update data"
// @Success      204 "No Content"
// @Failure      400 {string} string "Bad Request"
// @Failure      401 {string} string "Unauthorized"
// @Security     ApiKeyAuth
// @Router       /events [put]
func (hand *Handler) UpdateEvent(write http.ResponseWriter, req *http.Request) {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/transport/http/handler")
	ctx, span := tracer.Start(req.Context(), "Handler.Update")
	defer span.End()

	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		hand.log.Error("performer context missing", telemetry.TraceFields(ctx)...)
		write.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request UpdateEventRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		span.RecordError(err)
		hand.log.Warn("invalid update request body",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		write.WriteHeader(http.StatusBadRequest)
		return
	}

	span.SetAttributes(attribute.Int64("event.id", request.EventID))

	event := hand.conv.ToDomainUpdateEvent(request)

	if err := hand.srv.UpdateEvent(ctx, actor, event); err != nil {
		span.SetStatus(codes.Error, "service update failed")
		write.WriteHeader(http.StatusInternalServerError)
		return
	}

	hand.log.Info("event updated successfully",
		append([]zap.Field{zap.Int64("event_id", request.EventID)}, telemetry.TraceFields(ctx)...)...,
	)

	write.WriteHeader(http.StatusNoContent)
}
