package rest

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/ratelimit"
	"framenotes/api/internal/platform/session"
)

const (
	publicRequestsPerMinute    = 10
	probeRequestsPerMinute     = 120
	editorRequestsPerMinute    = 300
	clientRequestsPerMinute    = 600
	reviewRequestsPerMinute    = 600
	assistantRequestsPerMinute = 10
	credentialAttempts         = 5
	credentialLockoutWindow    = 15 * time.Minute
)

type Limiters struct {
	Public    *ratelimit.Limiter
	Probes    *ratelimit.Limiter
	Editors   *ratelimit.Limiter
	Clients   *ratelimit.Limiter
	Reviews   *ratelimit.Limiter
	Assistant *ratelimit.Limiter
	Logins    *ratelimit.Limiter
}

func NewLimiters() Limiters {
	return Limiters{
		Public:    ratelimit.New(publicRequestsPerMinute, time.Minute),
		Probes:    ratelimit.New(probeRequestsPerMinute, time.Minute),
		Editors:   ratelimit.New(editorRequestsPerMinute, time.Minute),
		Clients:   ratelimit.New(clientRequestsPerMinute, time.Minute),
		Reviews:   ratelimit.New(reviewRequestsPerMinute, time.Minute),
		Assistant: ratelimit.New(assistantRequestsPerMinute, time.Minute),
		Logins:    ratelimit.NewLockout(credentialAttempts, credentialLockoutWindow),
	}
}

type Projects interface {
	EditorAccess(ctx context.Context, editorID, projectID int64) (domain.ProjectAccess, error)
	ReviewAccess(ctx context.Context, token string) (domain.ProjectAccess, error)
}

type Access struct {
	probe         httpx.Access
	public        httpx.Access
	editor        httpx.Access
	editorProject httpx.Access
	review        httpx.Access
	assistant     httpx.Middleware
}

type accessKey struct{}

func NewAccess(sessions *session.Manager, limiters Limiters, projects Projects) Access {
	editor := httpx.Access{httpx.RateLimit(limiters.Clients, httpx.ClientIP), sessions.Authenticate, httpx.RateLimit(limiters.Editors, sessionEditorKey)}
	return Access{
		probe:         httpx.Access{httpx.RateLimit(limiters.Probes, httpx.ClientIP)},
		public:        httpx.Access{httpx.RateLimit(limiters.Public, httpx.ClientIP)},
		editor:        editor,
		editorProject: append(editor[:len(editor):len(editor)], resolveEditorProject(projects)),
		review:        httpx.Access{httpx.RateLimit(limiters.Reviews, httpx.ClientIP), resolveReviewProject(projects)},
		assistant:     httpx.RateLimit(limiters.Assistant, projectKey),
	}
}

func sessionEditorKey(r *http.Request) string {
	return strconv.FormatInt(session.EditorID(r.Context()), 10)
}

func projectKey(r *http.Request) string {
	return strconv.FormatInt(accessFrom(r.Context()).ProjectID, 10)
}

func accessFrom(ctx context.Context) domain.ProjectAccess {
	access, _ := ctx.Value(accessKey{}).(domain.ProjectAccess)
	return access
}

func withAccess(r *http.Request, access domain.ProjectAccess) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), accessKey{}, access))
}

func resolveEditorProject(projects Projects) httpx.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, err := httpx.PathInt(r, "id", domain.ErrProjectNotFound)
			if err != nil {
				httpx.WriteError(w, r, TranslateFailures(err))
				return
			}
			access, err := projects.EditorAccess(r.Context(), session.EditorID(r.Context()), id)
			if err != nil {
				httpx.WriteError(w, r, TranslateFailures(err))
				return
			}
			next(w, withAccess(r, access))
		}
	}
}

func resolveReviewProject(projects Projects) httpx.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			access, err := projects.ReviewAccess(r.Context(), r.PathValue("token"))
			if err != nil {
				httpx.WriteError(w, r, TranslateFailures(err))
				return
			}
			next(w, withAccess(r, access))
		}
	}
}

type EditorFinder interface {
	Find(ctx context.Context, id int64) (domain.Editor, error)
}

func NewSessionLookup(editors EditorFinder) session.Lookup {
	return func(ctx context.Context, editorID int64) (session.Identity, bool, error) {
		found, err := editors.Find(ctx, editorID)
		if errors.Is(err, domain.ErrEditorNotFound) {
			return session.Identity{}, false, nil
		}
		if err != nil {
			return session.Identity{}, false, err
		}
		return session.Identity{EditorID: found.ID}, true, nil
	}
}
