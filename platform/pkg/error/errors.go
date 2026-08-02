package error

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type APIError interface {
	error

	Message() string
	HTTPStatus() int
}

type HTTPError struct {
	msg  string
	code int
}

func (he HTTPError) Message() string {
	return he.msg
}

func (he HTTPError) HTTPStatus() int {
	return he.code
}

func (he HTTPError) Error() string {
	return he.msg
}

func NewHTTPError(msg string, code int) *HTTPError {
	return &HTTPError{
		msg:  msg,
		code: code,
	}
}

type GRPCError struct {
	msg  string
	code codes.Code
}

func (ge GRPCError) Message() string {
	return ge.msg
}

func (ge GRPCError) GRPCCode() codes.Code {
	return ge.code
}

func (ge GRPCError) HTTPStatus() int {
	switch ge.code {
	case codes.OK:
		return http.StatusOK
	case codes.Unknown:
		return http.StatusInternalServerError
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	case codes.FailedPrecondition:
		return http.StatusPreconditionFailed
	case codes.Aborted:
		return http.StatusConflict
	case codes.OutOfRange:
		return http.StatusBadRequest
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Internal:
		return http.StatusInternalServerError
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.DataLoss:
		return http.StatusInternalServerError
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

func (ge GRPCError) Error() string {
	return ge.msg
}

func NewGRPCError(msg string, code codes.Code) *GRPCError {
	return &GRPCError{
		msg:  msg,
		code: code,
	}
}

func FromGRPCError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	return NewGRPCError(st.Message(), st.Code())
}
