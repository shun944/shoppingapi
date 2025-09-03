package apperrors

type AppError struct {
	ErrCode
	Message string
	Err     error
}

func (myErr *AppError) Error() string {
	return myErr.Err.Error()
}

func (myErr *AppError) Unwrap() error {
	return myErr.Err
}

func (code ErrCode) Wrap(err error, message string) error {
	return &AppError{
		ErrCode: code,
		Message: message,
		Err:     err,
	}
}
