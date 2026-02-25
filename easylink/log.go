package easylink

import (
	"log/slog"
	"sync"
)

var (
	defaultLogger *slog.Logger
	loggerMu      sync.RWMutex
)

// SetDefaultLogger sets the logger used by the SDK for internal logs (requests, retries, token, etc.).
// If nil, no logging is performed. Use slog.Default() or a custom *slog.Logger.
func SetDefaultLogger(l *slog.Logger) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	defaultLogger = l
}

// DefaultLogger returns the current default logger (may be nil).
func DefaultLogger() *slog.Logger {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	return defaultLogger
}

func logInfo(msg string, args ...any) {
	loggerMu.RLock()
	l := defaultLogger
	loggerMu.RUnlock()
	if l != nil {
		l.Info(msg, args...)
	}
}

func logError(msg string, args ...any) {
	loggerMu.RLock()
	l := defaultLogger
	loggerMu.RUnlock()
	if l != nil {
		l.Error(msg, args...)
	}
}

func logDebug(msg string, args ...any) {
	loggerMu.RLock()
	l := defaultLogger
	loggerMu.RUnlock()
	if l != nil {
		l.Debug(msg, args...)
	}
}
