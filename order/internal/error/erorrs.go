package error

import (
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	"net/http"
)

var (
	ErrOrderNotFound          = errs.NewAPIError("order not found", http.StatusNotFound)
	ErrOrderAlreadyCanceled   = errs.NewAPIError("order already canceled", http.StatusConflict)
	ErrOrderAlreadyPaid       = errs.NewAPIError("order already paid", http.StatusConflict)
	ErrInvalidTransactionUUID = errs.NewAPIError("invalid transaction uuid", http.StatusBadRequest)
)
