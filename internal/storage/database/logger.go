package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/turtlepavlo/event-service/internal/lib/telemetry"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ZapGormLogger struct {
	ZapLogger *zap.Logger
	LogLevel  logger.LogLevel
}

func (log *ZapGormLogger) LogMode(level logger.LogLevel) logger.Interface {
	newLog := *log
	newLog.LogLevel = level
	return &newLog
}

func (log *ZapGormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if log.LogLevel < logger.Info {
		return
	}
	telemetry.WithTrace(ctx, log.ZapLogger).Info(fmt.Sprintf(msg, data...))
}

func (log *ZapGormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if log.LogLevel < logger.Warn {
		return
	}
	telemetry.WithTrace(ctx, log.ZapLogger).Warn(fmt.Sprintf(msg, data...))
}

func (log *ZapGormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if log.LogLevel < logger.Error {
		return
	}
	telemetry.WithTrace(ctx, log.ZapLogger).Error(fmt.Sprintf(msg, data...))
}

func (log *ZapGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if log.LogLevel <= logger.Silent {
		return
	}

	if err == nil {
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}

	elapsed := time.Since(begin)
	sqlQuery, rows := fc()

	telemetry.WithTrace(ctx, log.ZapLogger).Error("db query failed",
		zap.String("db.system", "postgresql"),
		zap.Duration("duration", elapsed),
		zap.Int64("rows", rows),
		zap.Error(err),
		zap.String("sql", sqlQuery),
	)
}
