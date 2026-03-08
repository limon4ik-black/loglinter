package english

import "log/slog"

func bad() {
	slog.Info("запуск сервера")      // want `\[english-only\] log message must be in English \(ASCII only\)`
	slog.Error("ошибка подключения") // want `\[english-only\] log message must be in English \(ASCII only\)`
}

func good() {
	slog.Info("starting server")
	slog.Error("connection failed")
}
