package usecase

import "log/slog"

func warnOnFailure(logger *slog.Logger, msg string, err error) {
	if err == nil || logger == nil {
		return
	}
	logger.Warn(msg, slog.String("err", err.Error()))
}
