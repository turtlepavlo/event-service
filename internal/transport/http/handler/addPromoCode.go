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

// AddPromoCode godoc
// @Summary      Add multiple promo codes to an existing event
// @Description  Adds a list of promo codes linked to an event.
// @Tags         promocodes
// @Accept       json
// @Produce      json
// @Param        request body handler.AddPromoCodeReq true "Promo codes data"
// @Success      201 {object} handler.AddPromoCodeResp
// @Failure      400 {string} string "Bad Request"
// @Failure      401 {string} string "Unauthorized"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /promocodes [post]
// @Security     ApiKeyAuth
func (h *Handler) AddPromoCode(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("event-service/internal/transport/http/handler")
	ctx, span := tracer.Start(r.Context(), "Handler.AddPromoCode")
	defer span.End()

	log := telemetry.WithTrace(ctx, h.log)

	actor, ok := ctx.Value(middleware.PerformerContextKey{}).(domain.Performer)
	if !ok {
		log.Error("performer context missing")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var request AddPromoCodeReq
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "decode failed")
		log.Warn("decode failed", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	promos := h.reqConv.ToDomainPromoCodes(request.Promos, request.EventID)
	ids, err := h.srv.AddPromoCodes(ctx, actor, promos)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "service add promos failed")
		log.Error("service add promos failed", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := h.respConv.ToRespAddPromoCodes(ids)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "encode failed")
		log.Error("encode response failed", zap.Error(err))
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
