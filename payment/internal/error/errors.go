package error

import (
	"google.golang.org/grpc/codes"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrInvalidOrderUUID     = errs.New("invalid order uuid", int(codes.InvalidArgument))
	ErrInvalidPaymentMethod = errs.New("invalid payment method", int(codes.InvalidArgument))
)
