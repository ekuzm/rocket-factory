package error

import (
	"net/http"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrOrderNotFound        = errs.New("order not found", http.StatusNotFound)
	ErrOrderAlreadyCanceled = errs.New("order already canceled", http.StatusConflict)
	ErrOrderAlreadyPaid     = errs.New("order already paid", http.StatusConflict)
	ErrInvalidTransactionID = errs.New("invalid transaction id", http.StatusBadRequest)
	ErrInvalidPartIDs       = errs.New("invalid part ids", http.StatusBadRequest)
)
