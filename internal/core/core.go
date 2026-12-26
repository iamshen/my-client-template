// Package core owns process-local lifecycle and status snapshots.
package core

import "sync"

type Status string

const (
	Ready   Status = "ready"
	Stopped Status = "stopped"
)

type Snapshot struct {
	Status   Status `json:"status"`
	Revision uint64 `json:"revision"`
}

type Event struct {
	Snapshot
	Reason string
}

// EventBus coalesces slow consumers to the latest complete snapshot.
type EventBus struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func (b *EventBus) Subscribe() (<-chan Event, func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs == nil {
		b.subs = make(map[chan Event]struct{})
	}
	ch := make(chan Event, 1)
	b.subs[ch] = struct{}{}
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}
}

func (b *EventBus) publish(e Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case <-ch:
		default:
		}
		ch <- e
	}
}

type Engine struct {
	mu     sync.Mutex
	state  Snapshot
	Events EventBus
}

func New() *Engine { return &Engine{state: Snapshot{Status: Ready}} }

func (e *Engine) Snapshot() Snapshot { e.mu.Lock(); defer e.mu.Unlock(); return e.state }

func (e *Engine) Reset() { e.change(Ready, "reset") }

func (e *Engine) Close() { e.change(Stopped, "shutdown") }

func (e *Engine) change(s Status, reason string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state.Status == Stopped {
		return
	}
	e.state = Snapshot{s, e.state.Revision + 1}
	e.Events.publish(Event{e.state, reason})
}
