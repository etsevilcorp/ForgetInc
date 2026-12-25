package logger

import "log/slog"

func Error(err error) slog.Attr {
	return slog.String("Error", err.Error())
}
