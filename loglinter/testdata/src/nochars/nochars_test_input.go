package nochars

import "log/slog"

func bad() {
	slog.Info("server started!")         // want `\[no-special-chars\] log message must not contain special characters \(! \? : ;\)`
	slog.Error("connection failed!!!")   // want `\[no-special-chars\] log message must not contain special characters \(! \? : ;\)`
	slog.Warn("something went wrong...") // want `\[no-special-chars\] log message must not contain repeated punctuation`
}

func good() {
	slog.Info("server started")
	slog.Error("connection failed")
	slog.Warn("something went wrong")
}
