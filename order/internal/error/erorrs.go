package error

import (
	"net/http"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrOrderNotFound        = errs.NewHTTPError("order not found", http.StatusNotFound)
	ErrOrderAlreadyCanceled = errs.NewHTTPError("order already canceled", http.StatusConflict)
	ErrOrderAlreadyPaid     = errs.NewHTTPError("order already paid", http.StatusConflict)
	ErrInvalidTransactionID = errs.NewHTTPError("invalid transaction id", http.StatusBadRequest)
	ErrInvalidPartIDs       = errs.NewHTTPError("invalid part ids", http.StatusBadRequest)
)
