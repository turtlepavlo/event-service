package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	_ "github.com/turtlepavlo/event-service/docs"
	"github.com/turtlepavlo/event-service/internal/lib/jwt"
	"github.com/turtlepavlo/event-service/internal/service"
	"github.com/turtlepavlo/event-service/internal/storage"
	"github.com/turtlepavlo/event-service/internal/storage/database"
	"github.com/turtlepavlo/event-service/internal/transport/consumer"
	"github.com/turtlepavlo/event-service/internal/transport/http/handler"
	"github.com/turtlepavlo/sso/pkg/logger"
	"github.com/turtlepavlo/sso/pkg/telemetry"
)

// @title Event Service API
// @version 1.0
// @description API for managing events, sectors, and ticket configurations.
// @securityDefinitions.apiKey ApiKeyAuth
// @in header
// @name Authorization

// @host localhost:6660
// @BasePath /api/v1
func main() {
	ctx, stopNotification := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	cfg, err := Load(ctx)
	if err != nil {
		log.Fatalf("config load failed: %v", err)
		return
	}

	zapLogger, shutdownLogger, err := logger.New(cfg.Logger)
	if err != nil {
		log.Fatalf("logger init failed: %v", err)
		return
	}

	defer stopNotification()
	defer func() {
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		if err := shutdownLogger(shutdownContext); err != nil && !errors.Is(err, syscall.ENOTTY) {
			zapLogger.Warn("logger shutdown error", zap.Error(err))
		}
	}()

	shutdownTracing, err := telemetry.InitTracing(ctx, cfg.Telemetry)
	if err != nil {
		zapLogger.Error("tracing init failed", zap.Error(err))
		return
	}
	defer func() {
		shutdownTracingContext, cancelTracing := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelTracing()
		if err := shutdownTracing(shutdownTracingContext); err != nil {
			zapLogger.Warn("tracing shutdown error", zap.Error(err))
		}
	}()

	db, err := database.New(ctx, cfg.DB, zapLogger)
	if err != nil {
		zapLogger.Error("database connection failed", zap.Error(err))
		return
	}
	defer func() {
		if closeError := db.Close(); closeError != nil {
			zapLogger.Warn("database close failed", zap.Error(closeError))
		}
	}()

	repository := storage.NewRepository(
		db.DB(),
		zapLogger,
	)

	eventService := service.NewEventService(
		repository,
		zapLogger,
	)

	jwtValidator := jwt.NewJWTValidator(
		cfg.Transport.JWTSecret,
		zapLogger,
	)

	kafkaBrokerAddr := fmt.Sprintf("%s:%d", cfg.Consumer.Host, cfg.Consumer.Port)

	paymentConsumer := consumer.NewConsumer(
		[]string{kafkaBrokerAddr},
		cfg.Consumer,
		zapLogger,
		eventService,
	)

	go paymentConsumer.Start(ctx)

	defer func() {
		if err := paymentConsumer.Close(); err != nil {
			zapLogger.Error("kafka consumer close failed", zap.Error(err))
		}
	}()

	eventHandler := handler.New(
		eventService,
		zapLogger,
		handler.NewConverter(),
	)

	router := handler.NewRouter(
		eventHandler,
		cfg.Transport,
		zapLogger,
		jwtValidator,
	)

	serverAddress := fmt.Sprintf("%s:%d", cfg.Transport.Host, cfg.Transport.Port)
	httpServer := &http.Server{
		Addr:              serverAddress,
		Handler:           router,
		ReadTimeout:       cfg.Transport.ReadTimeout,
		ReadHeaderTimeout: cfg.Transport.ReadHeaderTimeout,
		WriteTimeout:      cfg.Transport.WriteTimeout,
		IdleTimeout:       cfg.Transport.IdleTimeout,
		MaxHeaderBytes:    cfg.Transport.MaxHeaderBytes,
	}

	go func() {
		zapLogger.Info("http server starting", zap.String("addr", httpServer.Addr))
		if serveError := httpServer.ListenAndServe(); serveError != nil && !errors.Is(serveError, http.ErrServerClosed) {
			zapLogger.Error("listen and serve failed", zap.Error(serveError))
			stopNotification()
		}
	}()

	<-ctx.Done()
	zapLogger.Info("shutdown signal received")

	gracefulShutdownContext, cancelGraceful := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelGraceful()

	if shutdownError := httpServer.Shutdown(gracefulShutdownContext); shutdownError != nil {
		zapLogger.Error("server graceful shutdown error", zap.Error(shutdownError))
		return
	}

	zapLogger.Info("application stopped gracefully")
}
