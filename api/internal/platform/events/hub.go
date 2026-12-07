package events

import (
	"sync"

	"framenotes/api/internal/domain"
)

const subscriberBuffer = 512

type Subscription struct {
	Snapshot domain.Run
	Events   <-chan domain.RunEvent
	Cancel   func()
}

type stream struct {
	state       domain.Run
	subscribers map[chan domain.RunEvent]struct{}
}

type Hub struct {
	mu      sync.Mutex
	streams map[int64]*stream
}

func NewHub() *Hub {
	return &Hub{streams: map[int64]*stream{}}
}

func (h *Hub) Open(run domain.Run) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.streams[run.ID] = &stream{state: run, subscribers: map[chan domain.RunEvent]struct{}{}}
}

func (h *Hub) Update(runID int64, mutate func(run *domain.Run), event *domain.RunEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	current, found := h.streams[runID]
	if !found {
		return
	}
	if mutate != nil {
		mutate(&current.state)
	}
	if event == nil {
		return
	}
	for subscriber := range current.subscribers {
		select {
		case subscriber <- *event:
		default:
			delete(current.subscribers, subscriber)
			close(subscriber)
		}
	}
}

func (h *Hub) Close(runID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	current, found := h.streams[runID]
	if !found {
		return
	}
	for subscriber := range current.subscribers {
		close(subscriber)
	}
	clear(current.subscribers)
	delete(h.streams, runID)
}

func (h *Hub) Subscribe(runID int64) (Subscription, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	current, found := h.streams[runID]
	if !found {
		return Subscription{}, false
	}
	channel := make(chan domain.RunEvent, subscriberBuffer)
	current.subscribers[channel] = struct{}{}
	snapshot := current.state
	snapshot.Steps = append([]domain.Step(nil), current.state.Steps...)
	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, active := current.subscribers[channel]; active {
			delete(current.subscribers, channel)
			close(channel)
		}
	}
	return Subscription{Snapshot: snapshot, Events: channel, Cancel: cancel}, true
}
