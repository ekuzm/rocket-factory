package interceptor

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

func MappingErrors() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		grpcErr := &errs.GRPCError{}
		resp, err := handler(ctx, req)
		if err != nil {
			if errors.As(err, &grpcErr) {
				return nil, status.Error(grpcErr.GRPCCode(), grpcErr.Message())
			}

			return nil, status.Error(codes.Internal, err.Error())
		}

		return resp, nil
	}
}
