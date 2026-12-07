package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"

	"framenotes/api/internal/platform/failure"
)

const maxBodyBytes = 1 << 20

var errInvalidBody = failure.Invalid("Los datos no son válidos.")

func DecodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil || decoder.More() {
		return errInvalidBody
	}
	return nil
}

func PathInt(r *http.Request, name string, notFound error) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, notFound
	}
	return id, nil
}
