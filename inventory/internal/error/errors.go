package error

import (
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	"google.golang.org/grpc/codes"
)

var (
	ErrInvalidPartUUID = errs.New("invalid part uuid", int(codes.InvalidArgument))
	ErrNilFilter       = errs.New("filter is nil", int(codes.InvalidArgument))
	ErrPartNotFound    = errs.New("part not found", int(codes.NotFound))
)
