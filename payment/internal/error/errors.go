package error

import (
	"google.golang.org/grpc/codes"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrInvalidOrderUUID     = errs.NewGRPCError("invalid order uuid", codes.InvalidArgument)
	ErrInvalidPaymentMethod = errs.NewGRPCError("invalid payment method", codes.InvalidArgument)
)
