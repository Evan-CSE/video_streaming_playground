package logger

import (
	"log/slog"
	"os"
	"video_streaming/config"
)

func SetupLogger(cfg *config.Config) {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	// Use JSON handler for structured logging
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

func FailOnError(err error, msg string) {
	if err != nil {
		slog.Error(msg, "error", err)
	}
}
