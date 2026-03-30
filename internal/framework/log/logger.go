package log

import (
	"context"
	"io"
	"log/slog"
	"os"
)

type contextKey string

const traceIDKey contextKey = "trace_id"

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

func GetTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, ok := ctx.Value(traceIDKey).(string)
	if !ok {
		return ""
	}
	return v
}

type Logger interface {
	Info(ctx context.Context, message string, fields ...Field)
	InfoIf(ctx context.Context, needPrint bool, message string, fields ...Field)
	Debug(ctx context.Context, message string, fields ...Field)
	DebugIf(ctx context.Context, needPrint bool, message string, fields ...Field)
	Warn(ctx context.Context, message string, fields ...Field)
	WarnIf(ctx context.Context, needPrint bool, message string, fields ...Field)
	Error(ctx context.Context, message string, fields ...Field)
	ErrorIf(ctx context.Context, needPrint bool, message string, fields ...Field)
}

type ServiceLogger struct {
	base *slog.Logger
}

func NewLogger(level slog.Level, writer io.Writer) *ServiceLogger {
	if writer == nil {
		writer = os.Stdout
	}

	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: level,
	})

	return &ServiceLogger{
		base: slog.New(handler),
	}
}

func (sl *ServiceLogger) withContextFields(ctx context.Context, fields ...Field) []any {
	args := make([]any, 0, len(fields)+1)

	if traceID := GetTraceID(ctx); traceID != "" {
		args = append(args, slog.String("trace_id", traceID))
	}

	for _, f := range fields {
		args = append(args, f)
	}

	return args
}

func (sl *ServiceLogger) Info(ctx context.Context, message string, fields ...Field) {
	sl.base.InfoContext(ctx, message, sl.withContextFields(ctx, fields...)...)
}

func (sl *ServiceLogger) Debug(ctx context.Context, message string, fields ...Field) {
	sl.base.DebugContext(ctx, message, sl.withContextFields(ctx, fields...)...)
}

func (sl *ServiceLogger) Warn(ctx context.Context, message string, fields ...Field) {
	sl.base.WarnContext(ctx, message, sl.withContextFields(ctx, fields...)...)
}

func (sl *ServiceLogger) Error(ctx context.Context, message string, fields ...Field) {
	sl.base.ErrorContext(ctx, message, sl.withContextFields(ctx, fields...)...)
}

func (sl *ServiceLogger) InfoIf(ctx context.Context, needPrint bool, message string, fields ...Field) {
	if needPrint {
		sl.Info(ctx, message, fields...)
	}
}

func (sl *ServiceLogger) DebugIf(ctx context.Context, needPrint bool, message string, fields ...Field) {
	if needPrint {
		sl.Debug(ctx, message, fields...)
	}
}

func (sl *ServiceLogger) WarnIf(ctx context.Context, needPrint bool, message string, fields ...Field) {
	if needPrint {
		sl.Warn(ctx, message, fields...)
	}
}

func (sl *ServiceLogger) ErrorIf(ctx context.Context, needPrint bool, message string, fields ...Field) {
	if needPrint {
		sl.Error(ctx, message, fields...)
	}
}
