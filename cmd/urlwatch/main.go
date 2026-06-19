package main

import (
	"log/slog"
	"net/http"
	"os"

	"psykowatch/internal/api"
	"psykowatch/internal/checker"
	"psykowatch/internal/pool"
	"psykowatch/internal/store"
)

func main() {
	logger := newLogger()

	checker := checker.NewHTTPChecker(http.DefaultClient)
	runner := pool.NewRunner(checker)
	batchStore := store.NewMemoryStore()
	apiServer := api.NewServer(runner, batchStore)

	handler := api.RecoveryMiddleware(logger, api.CORSMiddleware(api.LoggingMiddleware(logger, apiServer.Routes())))
	addr := ":" + envOrDefault("PORT", "8080")

	logger.Info("demarrage du serveur", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("arret du serveur", "error", err)
		os.Exit(1)
	}
}

func newLogger() *slog.Logger {
	level := new(slog.LevelVar)
	switch os.Getenv("LOG_LEVEL") {
	case "debug":
		level.Set(slog.LevelDebug)
	case "warn":
		level.Set(slog.LevelWarn)
	case "error":
		level.Set(slog.LevelError)
	default:
		level.Set(slog.LevelInfo)
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
