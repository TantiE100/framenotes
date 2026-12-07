package failure

import (
	"errors"
	"time"
)

type Type int

const (
	TypeInvalid Type = iota + 1
	TypeNotFound
	TypeConflict
	TypeUnauthorized
	TypeForbidden
	TypeTooManyRequests
	TypeUnavailable
	TypeTooLarge
)

const (
	CodeInvalidData     = "invalid_data"
	CodeNotFound        = "not_found"
	CodeConflict        = "conflict"
	CodeUnauthorized    = "unauthorized"
	CodeForbidden       = "forbidden"
	CodeTooManyRequests = "rate_limited"
	CodeUnavailable     = "unavailable"
	CodeInternal        = "internal_error"
	CodeTooLarge        = "file_too_large"
)

var defaultCodes = map[Type]string{
	TypeInvalid:         CodeInvalidData,
	TypeNotFound:        CodeNotFound,
	TypeConflict:        CodeConflict,
	TypeUnauthorized:    CodeUnauthorized,
	TypeForbidden:       CodeForbidden,
	TypeTooManyRequests: CodeTooManyRequests,
	TypeUnavailable:     CodeUnavailable,
	TypeTooLarge:        CodeTooLarge,
}

type Error struct {
	Type       Type
	Message    string
	Code       string
	Field      string
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) WithCode(code string) *Error {
	copied := *e
	copied.Code = code
	return &copied
}

func (e *Error) WithField(field string) *Error {
	copied := *e
	copied.Field = field
	return &copied
}

func (e *Error) WithRetryAfter(retryAfter time.Duration) *Error {
	copied := *e
	copied.RetryAfter = retryAfter
	return &copied
}

func Invalid(message string) *Error {
	return newError(TypeInvalid, message)
}

func NotFound(message string) *Error {
	return newError(TypeNotFound, message)
}

func Conflict(message string) *Error {
	return newError(TypeConflict, message)
}

func Unauthorized(message string) *Error {
	return newError(TypeUnauthorized, message)
}

func Forbidden(message string) *Error {
	return newError(TypeForbidden, message)
}

func TooManyRequests(message string) *Error {
	return newError(TypeTooManyRequests, message)
}

func Unavailable(message string) *Error {
	return newError(TypeUnavailable, message)
}

func New(errorType Type, message string) *Error {
	return newError(errorType, message)
}

func TypeOf(err error) Type {
	var known *Error
	if errors.As(err, &known) {
		return known.Type
	}
	return 0
}

func newError(errorType Type, message string) *Error {
	return &Error{Type: errorType, Message: message, Code: defaultCodes[errorType]}
}
