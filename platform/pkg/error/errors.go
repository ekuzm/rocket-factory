package error

type APIError struct {
	Msg  string
	Code int
}

func (ae *APIError) Error() string {
	return ae.Msg
}

func New(msg string, code int) *APIError {
	return &APIError{
		Msg:  msg,
		Code: code,
	}
}
