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
	uploadLimit   = 60
	runLimit      = 30
	exportLimit   = 30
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
	run     httpx.Access
	export  httpx.Access
	lockout *ratelimit.Limiter
}

func byIP(r *http.Request) string {
	return httpx.ClientIP(r)
}

func byAccount(r *http.Request) string {
	return strconv.FormatInt(session.AccountID(r.Context()), 10)
}

const relaxedFactor = 1000

func newAccess(sessions *session.Manager, relaxed bool) access {
	factor := 1
	if relaxed {
		factor = relaxedFactor
	}
	probe := httpx.Access{httpx.RateLimit(ratelimit.New(probeLimit*factor, minuteWindow), byIP)}
	public := httpx.Access{httpx.RateLimit(ratelimit.New(publicLimit*factor, minuteWindow), byIP)}
	guest := httpx.Access{httpx.RateLimit(ratelimit.New(guestLimit*factor, minuteWindow), byIP)}
	account := httpx.Access{sessions.Authenticate, httpx.RateLimit(ratelimit.New(userLimit*factor, minuteWindow), byAccount)}
	limited := func(limit int, window time.Duration) httpx.Access {
		return append(append(httpx.Access{}, account...), httpx.RateLimit(ratelimit.New(limit*factor, window), byAccount))
	}
	return access{
		probe: probe, public: public, account: account, guest: guest,
		upload: limited(uploadLimit, hourWindow), run: limited(runLimit, hourWindow), export: limited(exportLimit, hourWindow),
		lockout: ratelimit.NewLockout(lockoutLimit, lockoutWindow),
	}
}
