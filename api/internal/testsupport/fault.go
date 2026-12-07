package testsupport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"framenotes/api/internal/platform/database"
)

var ErrInjected = errors.New("injected database failure")

type Fault struct {
	mu     sync.Mutex
	target int
	seen   int
	hit    bool
}

func (f *Fault) Arm(target int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.target, f.seen, f.hit = target, 0, false
}

func (f *Fault) Disarm() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.target = 0
	return f.hit
}

func (f *Fault) strike() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.target == 0 {
		return false
	}
	f.seen++
	if f.seen == f.target {
		f.hit = true
		return true
	}
	return false
}

type failingRow struct{}

func (failingRow) Scan(...any) error { return ErrInjected }

type faulty struct {
	inner database.Querier
	fault *Fault
}

func (q faulty) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if q.fault.strike() {
		return pgconn.CommandTag{}, ErrInjected
	}
	return q.inner.Exec(ctx, sql, arguments...)
}

func (q faulty) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	if q.fault.strike() {
		return nil, ErrInjected
	}
	return q.inner.Query(ctx, sql, arguments...)
}

func (q faulty) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	if q.fault.strike() {
		return failingRow{}
	}
	return q.inner.QueryRow(ctx, sql, arguments...)
}

func (e *Env) Faults() *Fault {
	fault := &Fault{}
	e.DB.Wrap(func(inner database.Querier) database.Querier { return faulty{inner: inner, fault: fault} })
	return fault
}

func (c *Client) Unchecked(method, path string, body any) Reply {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", c.env.Server.URL)
	return c.send(req, false)
}
