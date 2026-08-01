package error

import (
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	"google.golang.org/grpc/codes"
)

var (
	ErrInvalidOrderUUID     = errs.New("invalid order uuid", int(codes.InvalidArgument))
	ErrInvalidPaymentMethod = errs.New("invalid payment method", int(codes.InvalidArgument))
)
