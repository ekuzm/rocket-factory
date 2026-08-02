package error

import (
	"net/http"

	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	ErrOrderNotFound          = errs.New("order not found", http.StatusNotFound)
	ErrOrderAlreadyCanceled   = errs.New("order already canceled", http.StatusConflict)
	ErrOrderAlreadyPaid       = errs.New("order already paid", http.StatusConflict)
	ErrInvalidTransactionUUID = errs.New("invalid transaction uuid", http.StatusBadRequest)
	ErrInvalidPartUUIDs       = errs.New("invalid part uuids", http.StatusBadRequest)
)
