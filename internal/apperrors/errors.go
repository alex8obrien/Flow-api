package apperrors

import "errors"

type ApplicationError error

var (
	ErrInternal      ApplicationError = errors.New("internal error")
	ErrInvalid       ApplicationError = errors.New("invalid")
	ErrUnauthorised  ApplicationError = errors.New("unauthorised")
	ErrForbidden     ApplicationError = errors.New("forbidden")
	ErrNotFound      ApplicationError = errors.New("not found")
	ErrConflict      ApplicationError = errors.New("conflict detected")
	ErrUnavailable   ApplicationError = errors.New("unavailable")
	ErrUnprocessable ApplicationError = errors.New("unprocessable")
)

type Error struct {
	AppErr  error
	Cause   error
	Message string
}

func New(err ApplicationError, message string) *Error {
	return &Error{
		AppErr:  err,
		Message: message,
	}
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Is(target error) bool {
	return e != nil && errors.Is(e.AppErr, target)
}

func (e *Error) Unwrap() error { return e.Cause }

func Wrap(appErr ApplicationError, cause error, message string) *Error {
	return &Error{
		AppErr:  appErr,
		Cause:   cause,
		Message: message,
	}
}
