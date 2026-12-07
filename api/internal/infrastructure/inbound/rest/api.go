package rest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"framenotes/api/internal/application/account"
	"framenotes/api/internal/application/ask"
	"framenotes/api/internal/application/clip"
	"framenotes/api/internal/application/meeting"
	"framenotes/api/internal/application/notes"
	"framenotes/api/internal/application/search"
	"framenotes/api/internal/application/shared"
	"framenotes/api/internal/application/task"
	"framenotes/api/internal/application/transcript"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/session"
)

const apiPrefix = "/api"

type Pinger interface {
	Ping(ctx context.Context) error
}

type Dependencies struct {
	Accounts   *account.Service
	Meetings   *meeting.Service
	Transcript *transcript.Service
	Notes      *notes.Service
	Tasks      *task.Service
	Search     *search.Service
	Ask        *ask.Service
	Clips      *clip.Service
	Shared     *shared.Service
	Sessions   *session.Manager
	Database   Pinger
}

type API struct {
	Dependencies
	access access
}

func invalidField(message, field string) error {
	return failure.Invalid(message).WithField(field)
}

var (
	errBodyMissing   = failure.Invalid("Faltan datos en el pedido.")
	errCursorInvalid = domain.ErrCursorInvalid
)

func accountID(r *http.Request) int64 {
	return session.AccountID(r.Context())
}

func pathID(r *http.Request, name string, missing error) (int64, error) {
	return httpx.PathInt(r, name, missing)
}

func location(parts ...string) string {
	return apiPrefix + "/" + strings.Join(parts, "/")
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}

type optionalName struct {
	Present bool
	Value   *string
}

func (o *optionalName) UnmarshalJSON(raw []byte) error {
	o.Present = true
	if string(raw) == "null" {
		return nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

func encodeMeetingCursor(cursor *domain.MeetingCursor) *string {
	if cursor == nil {
		return nil
	}
	text := strconv.FormatInt(cursor.RecordedAt.UnixNano(), 10) + ":" + strconv.FormatInt(cursor.ID, 10)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(text))
	return &encoded
}

func decodeMeetingCursor(encoded string) (*domain.MeetingCursor, error) {
	if encoded == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errCursorInvalid
	}
	nanos, id, found := strings.Cut(string(raw), ":")
	if !found {
		return nil, errCursorInvalid
	}
	at, err := strconv.ParseInt(nanos, 10, 64)
	if err != nil {
		return nil, errCursorInvalid
	}
	meetingID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || meetingID <= 0 {
		return nil, errCursorInvalid
	}
	return &domain.MeetingCursor{RecordedAt: time.Unix(0, at).UTC(), ID: meetingID}, nil
}
