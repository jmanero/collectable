package migrations

import (
	"github.com/golang-migrate/migrate/v4"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger is a migrate.Logger adapter for zap.SugaredLogger
type Logger struct {
	*zap.SugaredLogger
	Level zapcore.Level
}

var _ migrate.Logger = Logger{}

// NewLogger creates a migration.Logger from a zap.Logger
func NewLogger(logger *zap.Logger, lvl zapcore.Level) Logger {
	return Logger{SugaredLogger: logger.Sugar(), Level: lvl}
}

// Printf logs an event at the configured Level
func (logger Logger) Printf(format string, args ...interface{}) {
	logger.Logf(logger.Level, format, args...)
}

// Verbose always returns true
func (logger Logger) Verbose() bool {
	return true
}
