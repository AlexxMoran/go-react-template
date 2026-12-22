package apperror

import (
	"errors"
	"net/http"
)

type Error struct {
	Status     int
	MessageKey string
	Message    string
	Fields     map[string]string
	Details    map[string]any
	Err        error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

func New(status int, messageKey, message string) *Error {
	return &Error{Status: status, MessageKey: messageKey, Message: message}
}

func Wrap(err error, status int, messageKey, message string) *Error {
	return &Error{Status: status, MessageKey: messageKey, Message: message, Err: err}
}

func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func NotFound(messageKey, message string) *Error {
	return New(http.StatusNotFound, messageKey, message)
}

func BadRequest(messageKey, message string) *Error {
	return New(http.StatusBadRequest, messageKey, message)
}

func Unauthorized(messageKey, message string) *Error {
	return New(http.StatusUnauthorized, messageKey, message)
}

func Forbidden(messageKey, message string) *Error {
	return New(http.StatusForbidden, messageKey, message)
}

func Conflict(messageKey, message string) *Error {
	return New(http.StatusConflict, messageKey, message)
}

func TooManyRequests(messageKey, message string) *Error {
	return New(http.StatusTooManyRequests, messageKey, message)
}

func Validation(message string, fields map[string]string) *Error {
	return &Error{
		Status:     http.StatusUnprocessableEntity,
		MessageKey: "validation_error",
		Message:    message,
		Fields:     fields,
	}
}

func Internal(err error) *Error {
	return &Error{
		Status:     http.StatusInternalServerError,
		MessageKey: "internal_error",
		Message:    "Internal server error",
		Err:        err,
	}
}
