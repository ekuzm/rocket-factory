package error

import (
	"google.golang.org/grpc/codes"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrInvalidPartID = errs.New("invalid part id", int(codes.InvalidArgument))
	ErrNilFilter     = errs.New("filter is nil", int(codes.InvalidArgument))
	ErrPartNotFound  = errs.New("part not found", int(codes.NotFound))
)
