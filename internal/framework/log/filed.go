package log

import "log/slog"

type Field = slog.Attr

func String(key, value string) Field {
	return slog.String(key, value)
}

func Int(key string, value int) Field {
	return slog.Int(key, value)
}

func Int64(key string, value int64) Field {
	return slog.Int64(key, value)
}

func Float64(key string, value float64) Field {
	return slog.Float64(key, value)
}

func Bool(key string, value bool) Field {
	return slog.Bool(key, value)
}

func Any(key string, value any) Field {
	return slog.Any(key, value)
}

func Error(err error) Field {
	if err == nil {
		return slog.String("error", "")
	}
	return slog.Any("error", err)
}
