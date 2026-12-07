package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/recovery"
	"framenotes/api/internal/platform/trace"
)

const (
	AgentConcurrency  = 4
	IngestConcurrency = 2
	ExportConcurrency = 2
)

type Lane string

const (
	LaneAgent   Lane = "agent"
	LaneIngest  Lane = "ingest"
	LaneExports Lane = "exports"
)

type Handler func(ctx context.Context, id int64) error

type binding struct {
	lane    Lane
	handler Handler
}

type lane struct {
	mu      sync.Mutex
	wake    *sync.Cond
	pending []domain.Job
	queued  map[domain.Job]bool
	workers int
}

type Queue struct {
	mu       sync.Mutex
	bindings map[domain.JobKind]binding
	lanes    map[Lane]*lane
	started  bool
	stopped  bool
	cancel   context.CancelFunc
	running  sync.WaitGroup
}

func New() *Queue {
	return &Queue{
		bindings: map[domain.JobKind]binding{},
		lanes: map[Lane]*lane{
			LaneAgent:   newLane(AgentConcurrency),
			LaneIngest:  newLane(IngestConcurrency),
			LaneExports: newLane(ExportConcurrency),
		},
	}
}

func newLane(workers int) *lane {
	current := &lane{queued: map[domain.Job]bool{}, workers: workers}
	current.wake = sync.NewCond(&current.mu)
	return current
}

func (q *Queue) Handle(kind domain.JobKind, target Lane, handler Handler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, found := q.lanes[target]; !found {
		panic(fmt.Sprintf("job lane %q does not exist", target))
	}
	q.bindings[kind] = binding{lane: target, handler: handler}
}

func (q *Queue) Start(ctx context.Context) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.started {
		return
	}
	q.started = true
	running, cancel := context.WithCancel(context.WithoutCancel(ctx))
	q.cancel = cancel
	for name, current := range q.lanes {
		for range current.workers {
			q.running.Add(1)
			go q.work(running, name, current)
		}
	}
}

func (q *Queue) Enqueue(ctx context.Context, job domain.Job) {
	q.mu.Lock()
	target, known := q.bindings[job.Kind]
	stopped := q.stopped
	q.mu.Unlock()
	if !known {
		slog.ErrorContext(ctx, "job kind has no handler", "kind", job.Kind, "id", job.ID)
		return
	}
	if stopped {
		slog.WarnContext(ctx, "job dropped because the queue is stopped", "kind", job.Kind, "id", job.ID)
		return
	}
	current := q.lanes[target.lane]
	current.mu.Lock()
	defer current.mu.Unlock()
	if current.queued[job] {
		return
	}
	current.queued[job] = true
	current.pending = append(current.pending, job)
	current.wake.Signal()
}

func (q *Queue) Stop() {
	q.mu.Lock()
	if q.stopped {
		q.mu.Unlock()
		return
	}
	q.stopped = true
	cancel := q.cancel
	q.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	for _, current := range q.lanes {
		current.mu.Lock()
		current.wake.Broadcast()
		current.mu.Unlock()
	}
	q.running.Wait()
}

func (q *Queue) work(ctx context.Context, name Lane, current *lane) {
	defer q.running.Done()
	for {
		job, more := current.next(ctx)
		if !more {
			return
		}
		q.run(ctx, name, job)
	}
}

func (l *lane) next(ctx context.Context) (domain.Job, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for len(l.pending) == 0 {
		if ctx.Err() != nil {
			return domain.Job{}, false
		}
		l.wake.Wait()
	}
	if ctx.Err() != nil {
		return domain.Job{}, false
	}
	job := l.pending[0]
	l.pending = l.pending[1:]
	delete(l.queued, job)
	return job, true
}

func (q *Queue) run(ctx context.Context, name Lane, job domain.Job) {
	ctx = trace.Start(ctx)
	q.mu.Lock()
	target := q.bindings[job.Kind]
	q.mu.Unlock()
	defer recovery.Log(ctx, "job panicked", "kind", job.Kind, "id", job.ID, "lane", name)
	slog.InfoContext(ctx, "job started", "kind", job.Kind, "id", job.ID, "lane", name)
	if err := target.handler(ctx, job.ID); err != nil {
		slog.ErrorContext(ctx, "job failed", "kind", job.Kind, "id", job.ID, "lane", name, "error", err)
		return
	}
	slog.InfoContext(ctx, "job finished", "kind", job.Kind, "id", job.ID, "lane", name)
}
