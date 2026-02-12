package handler

import (
	"encoding/json"
	"net/http"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"github.com/turtlepavlo/event-service/internal/transport/http/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

// MyPromos godoc
// @Summary      Get promos
// @Description  Get list of promos filtered by event_id with pagination.
// @Tags         promos
// @Accept       json
// @Produce      json
// @Param        request body handler.MyPromosReq true "Filter and Pagination"
// @Success      200 {object} handler.MyPromosRes
// @Failure      400 {string} string "Bad Request"
// @Failure      401 {string} string "Unauthorized"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /promos/search [post]
// @Security     ApiKeyAuth
func (h *Handler) MyPromos(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("/http/handler")
	ctx, span := tracer.Start(r.Context(), "Handler.MyPromos")
	defer span.End()

	log := telemetry.WithTrace(ctx, h.log)
	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		log.Error("performer context missing")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request MyPromosReq
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "decode failed")
		log.Warn("decode failed", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	promos, early, bundles, _, err := h.srv.GetPromos(ctx, actor, request.EventID, request.Limit, request.Offset)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "service get promos failed")
		log.Error("service get promos failed", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := h.respConv.ToRespMyPromos(promos, early, bundles)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "encode failed")
		log.Error("encode response failed", zap.Error(err))
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
