package domain

import "errors"

type ErrorKind int

const (
	ErrorKindInvalid ErrorKind = iota + 1
	ErrorKindNotFound
	ErrorKindConflict
	ErrorKindUnauthorized
	ErrorKindUnavailable
	ErrorKindForbidden
)

type Error struct {
	Kind    ErrorKind
	Message string
	Code    string
	Field   string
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

func KindOf(err error) ErrorKind {
	var known *Error
	if errors.As(err, &known) {
		return known.Kind
	}
	return 0
}

func invalid(message string) *Error {
	return &Error{Kind: ErrorKindInvalid, Message: message}
}

func notFound(message string) *Error {
	return &Error{Kind: ErrorKindNotFound, Message: message}
}

func conflict(message string) *Error {
	return &Error{Kind: ErrorKindConflict, Message: message}
}

func unauthorized(message string) *Error {
	return &Error{Kind: ErrorKindUnauthorized, Message: message}
}

func unavailable(message string) *Error {
	return &Error{Kind: ErrorKindUnavailable, Message: message}
}

func forbidden(message string) *Error {
	return &Error{Kind: ErrorKindForbidden, Message: message}
}
