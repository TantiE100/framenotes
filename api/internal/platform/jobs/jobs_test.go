package jobs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/trace"
)

const wait = 5 * time.Second

func started(t *testing.T) *Queue {
	t.Helper()
	queue := New()
	t.Cleanup(queue.Stop)
	return queue
}

func eventually(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(wait)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTheMediaLaneRunsOneJobAtATime(t *testing.T) {
	queue := started(t)
	var running, peak, done atomic.Int32
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		now := running.Add(1)
		for {
			seen := peak.Load()
			if now <= seen || peak.CompareAndSwap(seen, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		running.Add(-1)
		done.Add(1)
		return nil
	})
	queue.Start(context.Background())
	for id := int64(1); id <= 5; id++ {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: id})
	}
	eventually(t, func() bool { return done.Load() == 5 })
	if peak.Load() != 1 {
		t.Fatalf("media jobs must run one by one, peak %d", peak.Load())
	}
}

func TestTheMediaLaneKeepsOrder(t *testing.T) {
	queue := started(t)
	var mu sync.Mutex
	var order []int64
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, id)
		return nil
	})
	queue.Start(context.Background())
	for id := int64(1); id <= 4; id++ {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: id})
	}
	eventually(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(order) == 4 })
	for i, id := range order {
		if id != int64(i+1) {
			t.Fatalf("order %v", order)
		}
	}
}

func TestTheAILaneRunsInParallelUpToItsLimit(t *testing.T) {
	queue := started(t)
	var running, peak atomic.Int32
	release := make(chan struct{})
	var finished atomic.Int32
	queue.Handle(domain.JobKindWriteNotes, LaneAI, func(ctx context.Context, id int64) error {
		now := running.Add(1)
		for {
			seen := peak.Load()
			if now <= seen || peak.CompareAndSwap(seen, now) {
				break
			}
		}
		<-release
		running.Add(-1)
		finished.Add(1)
		return nil
	})
	queue.Start(context.Background())
	for id := int64(1); id <= AIConcurrency*2; id++ {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindWriteNotes, ID: id})
	}
	eventually(t, func() bool { return running.Load() == AIConcurrency })
	time.Sleep(50 * time.Millisecond)
	if running.Load() != AIConcurrency {
		t.Fatalf("exactly the limit runs together, got %d", running.Load())
	}
	close(release)
	eventually(t, func() bool { return finished.Load() == AIConcurrency*2 })
	if peak.Load() != AIConcurrency {
		t.Fatalf("peak %d", peak.Load())
	}
}

func TestLanesDoNotBlockEachOther(t *testing.T) {
	queue := started(t)
	block := make(chan struct{})
	defer close(block)
	var aiDone atomic.Bool
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		<-block
		return nil
	})
	queue.Handle(domain.JobKindFollowUp, LaneAI, func(ctx context.Context, id int64) error {
		aiDone.Store(true)
		return nil
	})
	queue.Start(context.Background())
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: 1})
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindFollowUp, ID: 1})
	eventually(t, aiDone.Load)
}

func TestJobsQueuedBeforeStartRunAfterIt(t *testing.T) {
	queue := started(t)
	var ran atomic.Int64
	queue.Handle(domain.JobKindFollowUp, LaneAI, func(ctx context.Context, id int64) error {
		ran.Store(id)
		return nil
	})
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindFollowUp, ID: 9})
	queue.Start(context.Background())
	queue.Start(context.Background())
	eventually(t, func() bool { return ran.Load() == 9 })
}

func TestTheSameWaitingJobIsQueuedOnce(t *testing.T) {
	queue := started(t)
	var runs atomic.Int32
	queue.Handle(domain.JobKindFollowUp, LaneAI, func(ctx context.Context, id int64) error {
		runs.Add(1)
		return nil
	})
	for range 5 {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindFollowUp, ID: 3})
	}
	queue.Start(context.Background())
	eventually(t, func() bool { return runs.Load() >= 1 })
	time.Sleep(50 * time.Millisecond)
	if runs.Load() != 1 {
		t.Fatalf("duplicates collapse, ran %d times", runs.Load())
	}
}

type logCapture struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (c *logCapture) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buffer.Write(data)
}

func (c *logCapture) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buffer.String()
}

func captureLogs(t *testing.T) *logCapture {
	t.Helper()
	capture := &logCapture{}
	previous := slog.Default()
	slog.SetDefault(slog.New(trace.NewHandler(slog.NewJSONHandler(capture, nil))))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return capture
}

func TestAPanicOrAnErrorDoesNotStopTheLane(t *testing.T) {
	logs := captureLogs(t)
	queue := started(t)
	var after atomic.Bool
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		switch id {
		case 1:
			panic("boom")
		case 2:
			return errors.New("it failed")
		}
		after.Store(true)
		return nil
	})
	queue.Start(context.Background())
	for id := int64(1); id <= 3; id++ {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: id})
	}
	eventually(t, after.Load)
	output := logs.String()
	for _, expected := range []string{`"msg":"job panicked"`, `"panic":"boom"`, `"msg":"job failed"`, "it failed", `"msg":"job finished"`} {
		if !strings.Contains(output, expected) {
			t.Fatalf("the log must contain %s:\n%s", expected, output)
		}
	}
}

func TestEveryJobGetsItsOwnTrace(t *testing.T) {
	queue := started(t)
	var mu sync.Mutex
	traces := map[string]bool{}
	queue.Handle(domain.JobKindFollowUp, LaneAI, func(ctx context.Context, id int64) error {
		mu.Lock()
		defer mu.Unlock()
		traces[trace.ID(ctx)] = true
		return nil
	})
	queue.Start(context.Background())
	for id := int64(1); id <= 3; id++ {
		queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindFollowUp, ID: id})
	}
	eventually(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(traces) == 3 })
	if traces[""] {
		t.Fatal("a job without a trace id")
	}
}

func TestStopCancelsTheRunningJobAndWaitsForIt(t *testing.T) {
	queue := New()
	entered := make(chan struct{})
	var finished atomic.Bool
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		close(entered)
		<-ctx.Done()
		finished.Store(true)
		return ctx.Err()
	})
	var untouched atomic.Bool
	queue.Handle(domain.JobKindFollowUp, LaneMedia, func(ctx context.Context, id int64) error {
		untouched.Store(true)
		return nil
	})
	queue.Start(context.Background())
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: 1})
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindFollowUp, ID: 1})
	<-entered
	queue.Stop()
	if !finished.Load() {
		t.Fatal("Stop must wait for the running job")
	}
	if untouched.Load() {
		t.Fatal("jobs still waiting are not started after Stop")
	}
	queue.Stop()
}

func TestAfterStopNewJobsAreDropped(t *testing.T) {
	logs := captureLogs(t)
	queue := New()
	var ran atomic.Bool
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		ran.Store(true)
		return nil
	})
	queue.Start(context.Background())
	queue.Stop()
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: 1})
	time.Sleep(30 * time.Millisecond)
	if ran.Load() || !strings.Contains(logs.String(), "job dropped") {
		t.Fatalf("dropped and logged: %s", logs.String())
	}
}

func TestStopWithoutStartIsFine(t *testing.T) {
	New().Stop()
}

func TestAJobKindWithoutHandlerIsLogged(t *testing.T) {
	logs := captureLogs(t)
	queue := started(t)
	queue.Enqueue(context.Background(), domain.Job{Kind: "unknown", ID: 1})
	if !strings.Contains(logs.String(), "no handler") {
		t.Fatalf("got %s", logs.String())
	}
}

func TestHandlingAnUnknownLanePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic")
		}
	}()
	New().Handle(domain.JobKindPrepare, "gpu", func(context.Context, int64) error { return nil })
}

func TestTheClipsLaneRunsApartFromMedia(t *testing.T) {
	queue := started(t)
	release := make(chan struct{})
	var clipDone atomic.Bool
	queue.Handle(domain.JobKindPrepare, LaneMedia, func(ctx context.Context, id int64) error {
		<-release
		return nil
	})
	queue.Handle(domain.JobKindRenderClip, LaneClips, func(ctx context.Context, id int64) error {
		clipDone.Store(true)
		return nil
	})
	queue.Start(context.Background())
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindPrepare, ID: 1})
	queue.Enqueue(context.Background(), domain.Job{Kind: domain.JobKindRenderClip, ID: 1})
	eventually(t, clipDone.Load)
	close(release)
}
