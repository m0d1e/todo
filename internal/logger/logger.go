package logger

import (
	"log/slog"
	"os"
)

type LogLevel string

const (
	DEBUG LogLevel = "debug"
	INFO  LogLevel = "info"
	WARN  LogLevel = "warn"
	ERROR LogLevel = "error"
)

type Logger struct {
	*slog.Logger
}

func New(level LogLevel) *Logger {
	var logLevel slog.Level
	switch level {
	case DEBUG:
		logLevel = slog.LevelDebug
	case INFO:
		logLevel = slog.LevelInfo
	case WARN:
		logLevel = slog.LevelWarn
	case ERROR:
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	options := &slog.HandlerOptions{
		Level:     logLevel,
		AddSource: false,
	}

	// handler := slog.NewJSONHandler(os.Stdout, options)
	handler := slog.NewTextHandler(os.Stdout, options)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return &Logger{logger}
}