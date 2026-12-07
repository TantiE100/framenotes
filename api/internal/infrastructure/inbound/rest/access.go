package rest

import (
	"net/http"
	"strconv"
	"time"

	"framenotes/api/internal/platform/httpx"
	"framenotes/api/internal/platform/ratelimit"
	"framenotes/api/internal/platform/session"
)

const (
	probeLimit    = 600
	publicLimit   = 10
	userLimit     = 600
	guestLimit    = 600
	uploadLimit   = 20
	clipLimit     = 30
	askLimit      = 10
	minuteWindow  = time.Minute
	hourWindow    = time.Hour
	lockoutLimit  = 5
	lockoutWindow = 15 * time.Minute
)

type access struct {
	probe   httpx.Access
	public  httpx.Access
	account httpx.Access
	guest   httpx.Access
	upload  httpx.Access
	clip    httpx.Access
	ask     httpx.Access
	lockout *ratelimit.Limiter
}

func byIP(r *http.Request) string {
	return httpx.ClientIP(r)
}

func byAccount(r *http.Request) string {
	return strconv.FormatInt(session.AccountID(r.Context()), 10)
}

func newAccess(sessions *session.Manager) access {
	probe := httpx.Access{httpx.RateLimit(ratelimit.New(probeLimit, minuteWindow), byIP)}
	public := httpx.Access{httpx.RateLimit(ratelimit.New(publicLimit, minuteWindow), byIP)}
	guest := httpx.Access{httpx.RateLimit(ratelimit.New(guestLimit, minuteWindow), byIP)}
	account := httpx.Access{sessions.Authenticate, httpx.RateLimit(ratelimit.New(userLimit, minuteWindow), byAccount)}
	limited := func(limit int, window time.Duration) httpx.Access {
		return append(append(httpx.Access{}, account...), httpx.RateLimit(ratelimit.New(limit, window), byAccount))
	}
	return access{
		probe: probe, public: public, account: account, guest: guest,
		upload: limited(uploadLimit, hourWindow), clip: limited(clipLimit, hourWindow), ask: limited(askLimit, minuteWindow),
		lockout: ratelimit.NewLockout(lockoutLimit, lockoutWindow),
	}
}
