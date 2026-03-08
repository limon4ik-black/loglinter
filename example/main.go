package main

import (
	"log/slog"

	"go.uber.org/zap"
)

func main() {
	password := "secret123"
	logger, _ := zap.NewProduction()

	slog.Info("Starting server on port 8080")
	slog.Error("ошибка подключения")
	slog.Warn("something went wrong!!!")
	slog.Info("user password: " + password)
	logger.Info("Starting zap logger")
	slog.Info("server_key loaded")
	slog.Info("starting server on port 8080")
	slog.Info("connection failed")
	logger.Info("starting zap logger")
}
