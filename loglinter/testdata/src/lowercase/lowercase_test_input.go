package lowercase

import "log/slog"

func bad() {
	slog.Info("Starting server")    // want `\[lowercase\] log message must start with a lowercase letter`
	slog.Error("Failed to connect") // want `\[lowercase\] log message must start with a lowercase letter`
}

func good() {
	slog.Info("starting server")
	slog.Error("failed to connect")
}
