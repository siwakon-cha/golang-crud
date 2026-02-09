package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrAlreadyExists     = errors.New("resource already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInternalServer    = errors.New("internal server error")
	ErrBadRequest        = errors.New("bad request")
	ErrConflict          = errors.New("conflict")
	ErrUnprocessable     = errors.New("unprocessable entity")
	ErrServiceUnavailable = errors.New("service unavailable")
)

type AppError struct {
	Err     error
	Message string
	Code    int
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Err.Error()
}

func NewAppError(err error, message string, code int) *AppError {
	return &AppError{
		Err:     err,
		Message: message,
		Code:    code,
	}
}

func NotFound(message string) *AppError {
	return NewAppError(ErrNotFound, message, 404)
}

func AlreadyExists(message string) *AppError {
	return NewAppError(ErrAlreadyExists, message, 409)
}

func InvalidInput(message string) *AppError {
	return NewAppError(ErrInvalidInput, message, 400)
}

func InternalServer(message string) *AppError {
	return NewAppError(ErrInternalServer, message, 500)
}

func BadRequest(message string) *AppError {
	return NewAppError(ErrBadRequest, message, 400)
}
