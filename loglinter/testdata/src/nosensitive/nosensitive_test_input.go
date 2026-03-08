package nosensitive

import "log/slog"

func bad() {
	password := "secret123"
	token := "eyJhbGciOiJIUzI1NiJ9"

	slog.Info("user password: " + password) // want `\[no-sensitive\] log message may expose sensitive data \(keyword: password\)`
	slog.Info("token: " + token)            // want `\[no-sensitive\] log message may expose sensitive data \(keyword: token\)`
}

func good() {
	slog.Info("user authenticated successfully")
	slog.Info("request completed")
}
