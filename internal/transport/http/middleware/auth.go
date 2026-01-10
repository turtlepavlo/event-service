package middleware

import (
	"context"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
)

type PerformerContextKey struct{}

const authorization = "Authorization"
const bearer = "Bearer"

type TokenValidator interface {
	Validate(ctx context.Context, token string) (*domain.Performer, error)
}

func Auth(validator TokenValidator, zapLog *zap.Logger) func(http.Handler) http.Handler {
	if zapLog == nil {
		zapLog = zap.NewNop()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			authHeader := r.Header.Get(authorization)
			if authHeader == "" {
				zapLog.Warn("auth header missing",
					append([]zap.Field{zap.String("path", r.URL.Path)}, telemetry.TraceFields(ctx)...)...,
				)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != bearer {
				zapLog.Warn("invalid auth header format",
					append([]zap.Field{zap.String("path", r.URL.Path)}, telemetry.TraceFields(ctx)...)...,
				)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			performer, err := validator.Validate(ctx, parts[1])
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			span := trace.SpanFromContext(ctx)
			span.SetAttributes(
				attribute.Int64("user_id", performer.ID),
				attribute.String("user_role", performer.Role),
			)

			ctx = context.WithValue(ctx, PerformerContextKey{}, *performer)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
