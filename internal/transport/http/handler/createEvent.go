package handler

import (
	"encoding/json"
	"net/http"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"github.com/turtlepavlo/event-service/internal/transport/http/middleware"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

// CreateEvent godoc
// @Summary      Create a new event
// @Description  Creates a new event record and initiates CDC via Postgres for downstream processing.
// @Tags         events
// @Accept       json
// @Produce      json
// @Param        event body handler.CreateEventRequest true "Event creation data"
// @Success      201 {object} handler.CreateEventResponse
// @Failure      401 {object} map[string]string "Unauthorized"
// @Router       /events [post]
// @Security     ApiKeyAuth
func (hand *Handler) CreateEvent(write http.ResponseWriter, req *http.Request) {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/transport/http/handler")
	ctx, span := tracer.Start(req.Context(), "Handler.Create")
	defer span.End()

	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		hand.log.Error("performer context missing", telemetry.TraceFields(ctx)...)
		write.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request CreateEventRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		hand.log.Warn("decode failed", append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...)
		write.WriteHeader(http.StatusBadRequest)
		return
	}

	event := hand.conv.ToDomainCreateEvent(request)

	id, err := hand.srv.CreateEvent(ctx, actor, event)
	if err != nil {
		write.WriteHeader(http.StatusInternalServerError)
		return
	}

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusCreated)
	json.NewEncoder(write).Encode(CreateEventResponse{EventID: id})
}
