package logging

import (
	"context"
	"github.com/flastors/gw-currency-wallet/pkg/utils/reqid"
	"io"
	"log/slog"
	"os"
	"strings"
)

type Logger struct {
	inner *slog.Logger
	file  *os.File
}

// levelStr: строка уровня (debug, info, warn, error).
// filePath: путь к файлу логов. Если пустой, пишется только в stdout.
func New(levelStr, filePath string) (*Logger, error) {
	var level slog.Level
	if levelStr == "" {
		levelStr = "info"
	}
	if err := level.UnmarshalText([]byte(strings.ToLower(levelStr))); err != nil {
		level = slog.LevelInfo
	}

	var writers []io.Writer
	writers = append(writers, os.Stdout)

	var file *os.File
	if filePath != "" {
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		writers = append(writers, f)
		file = f
	}

	multiWriter := io.MultiWriter(writers...)

	opts := &slog.HandlerOptions{
		Level: level,
	}
	handler := slog.NewJSONHandler(multiWriter, opts)

	return &Logger{
		inner: slog.New(handler),
		file:  file,
	}, nil
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.inner.InfoContext(ctx, msg, args...)
}

func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.inner.WarnContext(ctx, msg, args...)
}

func (l *Logger) Error(ctx context.Context, msg string, err error, args ...any) {
	allArgs := append(args, slog.Any("error", err))
	l.inner.ErrorContext(ctx, msg, allArgs...)
}

func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.inner.DebugContext(ctx, msg, args...)
}

func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		inner: l.inner.With(args...),
		file:  l.file,
	}
}
func (l *Logger) InfoWithReqID(ctx context.Context, msg string, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Info(ctx, msg, args...)
}

func (l *Logger) DebugWithReqID(ctx context.Context, msg string, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Debug(ctx, msg, args...)
}

// ErrorWithReqID — аналогично для ошибок
func (l *Logger) ErrorWithReqID(ctx context.Context, msg string, err error, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Error(ctx, msg, err, args...)
}

func (l *Logger) WarnWithReqID(ctx context.Context, msg string, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Warn(ctx, msg, args...)
}
