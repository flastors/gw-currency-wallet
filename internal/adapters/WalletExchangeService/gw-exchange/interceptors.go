package gw_exchange

import (
	"context"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"time"

	"google.golang.org/grpc"
)

// unaryLoggerInterceptor логирует все unary-запросы
func unaryLoggerInterceptor(logger *logging.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

		start := time.Now()
		logger.Info(ctx, "gRPC request started", "method", method)

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)
		if err != nil {
			logger.ErrorWithReqID(ctx, "gRPC request failed",
				err,
				"method", method,
				"duration_ms", duration.Milliseconds(),
			)
		} else {
			logger.InfoWithReqID(ctx, "gRPC request completed",
				"method", method,
				"duration_ms", duration.Milliseconds())
		}

		return err
	}
}

// unaryTimeoutInterceptor добавляет таймаут, если его нет в контексте
func unaryTimeoutInterceptor(defaultTimeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

		// Если в контексте уже есть дедлайн — не меняем его
		if _, ok := ctx.Deadline(); ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		timeoutCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		return invoker(timeoutCtx, method, req, reply, cc, opts...)
	}
}
