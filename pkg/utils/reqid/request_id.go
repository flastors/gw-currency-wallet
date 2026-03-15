package reqid

import (
	"context"

	"github.com/rs/xid"
)

type contextKey string

const reqIDKey contextKey = "request_id"

func New() string {
	return xid.New().String()
}

func FromContext(ctx context.Context) string {
	if reqID, ok := ctx.Value(reqIDKey).(string); ok {
		return reqID
	}
	return ""
}

func WithContext(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, reqIDKey, reqID)
}

func NewContext(ctx context.Context) context.Context {
	reqID := New()
	return WithContext(ctx, reqID)
}
