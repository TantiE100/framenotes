package rest

import (
	"errors"
	"net/http"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
)

var failureTypes = map[domain.ErrorKind]failure.Type{
	domain.ErrorKindInvalid:      failure.TypeInvalid,
	domain.ErrorKindNotFound:     failure.TypeNotFound,
	domain.ErrorKindConflict:     failure.TypeConflict,
	domain.ErrorKindUnauthorized: failure.TypeUnauthorized,
	domain.ErrorKindForbidden:    failure.TypeForbidden,
	domain.ErrorKindUnavailable:  failure.TypeUnavailable,
	domain.ErrorKindTooLarge:     failure.TypeTooLarge,
}

func TranslateFailures(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		err = domain.ErrFileTooLarge
	}
	var known *domain.Error
	if !errors.As(err, &known) {
		return err
	}
	translated := failure.New(failureTypes[known.Kind], known.Message)
	if known.Code != "" {
		translated = translated.WithCode(known.Code)
	}
	if known.Field != "" {
		translated = translated.WithField(known.Field)
	}
	return translated
}
