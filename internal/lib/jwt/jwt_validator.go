package jwt

import (
	"context"
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/turtlepavlo/event-service/internal/domain"
	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.uber.org/zap"
)

var (
	ErrInvalidToken = errors.New("invalid token")
)

type JWTValidator struct {
	secretKey []byte
	log       *zap.Logger
}

func NewJWTValidator(secret string, log *zap.Logger) *JWTValidator {
	return &JWTValidator{
		secretKey: []byte(secret),
		log:       log,
	}
}

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func (validator *JWTValidator) Validate(ctx context.Context, tokenString string) (*domain.Performer, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return validator.secretKey, nil
	})

	if err != nil {
		validator.log.Warn("token parsing failed",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		validator.log.Warn("invalid token claims or token expired",
			telemetry.TraceFields(ctx)...,
		)
		return nil, ErrInvalidToken
	}

	return &domain.Performer{
		ID:   claims.UserID,
		Role: claims.Role,
	}, nil
}
