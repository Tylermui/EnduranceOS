// Package events fans out "data changed" notifications to Server-Sent Events
// subscribers so the dashboard can refresh as soon as new Garmin data lands.
package events

import (
	"encoding/json"
	"sync"
	"time"
)

type Event struct {
	Type   string    `json:"type"`   // "sync" | "data"
	Topics []string  `json:"topics"` // which datasets changed, e.g. ["daily","sleep"]
	At     time.Time `json:"at"`
	Error  string    `json:"error,omitempty"`
}

func (e Event) JSON() []byte {
	b, _ := json.Marshal(e)
	return b
}

type Broker struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func NewBroker() *Broker { return &Broker{subs: map[chan Event]struct{}{}} }

// Subscribe returns a channel of events and a cancel func.
func (b *Broker) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 16)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
}

// Publish delivers e to every subscriber, dropping it for slow subscribers
// rather than blocking the syncer.
func (b *Broker) Publish(e Event) {
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
		}
	}
}
