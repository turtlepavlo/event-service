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
func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var tracer = otel.Tracer("github.com/turtlepavlo/event-service/internal/transport/http/handler")
	ctx, span := tracer.Start(r.Context(), "Handler.Create")
	defer span.End()

	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		telemetry.WithTrace(ctx, h.log).Error("performer context missing")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		telemetry.WithTrace(ctx, h.log).Warn("decode failed", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	event := h.conv.ToDomainCreateEvent(request)

	id, err := h.srv.CreateEvent(ctx, actor, event)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(CreateEventResponse{EventID: id}); err != nil {
		h.log.Error("encode create event response failed", zap.Error(err))
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

}
