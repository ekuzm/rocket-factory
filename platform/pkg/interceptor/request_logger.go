package interceptor

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
)

func RequestLogger() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)
		if err != nil {
			slog.Warn(
				"grpc request finished",
				slog.String("method", info.FullMethod),
				slog.Duration("duration", duration),
				slog.Any("error", err),
			)

			return resp, err
		}

		slog.Debug(
			"grpc request finished",
			slog.String("method", info.FullMethod),
			slog.Duration("duration", duration),
		)

		return resp, nil
	}
}
