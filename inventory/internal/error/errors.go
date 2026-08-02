package error

import (
	"google.golang.org/grpc/codes"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrInvalidPartID = errs.NewGRPCError("invalid part id", codes.InvalidArgument)
	ErrNilFilter     = errs.NewGRPCError("filter is nil", codes.InvalidArgument)
	ErrPartNotFound  = errs.NewGRPCError("part not found", codes.NotFound)
)
