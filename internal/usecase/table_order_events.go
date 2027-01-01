package usecase

import (
	"sync"
	"uuid"
)

const (
	TableOrderEventCreated = "table_order.created"
	TableOrderEventUpdated = "table_order.updated"
)

// TableOrderEvent is a lightweight notification pushed over SSE when a store's table orders change.
type TableOrderEvent struct {
	Type   string    `json:"type"`
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

// TableOrderEventBroker fans out order events to connected subscribers scoped by storeID.
// Swap the implementation for Postgres LISTEN/NOTIFY or Redis pub/sub when scaling past 1 pod.
type TableOrderEventBroker interface {
	Publish(storeID uuid.UUID, ev TableOrderEvent)
	Subscribe(storeID uuid.UUID) (<-chan TableOrderEvent, func())
	CloseAll()
}

type inMemoryTableOrderBroker struct {
	mu     sync.RWMutex
	subs   map[uuid.UUID]map[chan TableOrderEvent]struct{}
	closed bool
}

// NewTableOrderEventBroker returns an in-memory per-store event broker.
func NewTableOrderEventBroker() TableOrderEventBroker {
	return &inMemoryTableOrderBroker{
		subs: make(map[uuid.UUID]map[chan TableOrderEvent]struct{}),
	}
}

func (b *inMemoryTableOrderBroker) Subscribe(storeID uuid.UUID) (<-chan TableOrderEvent, func()) {
	ch := make(chan TableOrderEvent, 16)

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		close(ch)
		return ch, func() {}
	}
	set := b.subs[storeID]
	if set == nil {
		set = make(map[chan TableOrderEvent]struct{})
		b.subs[storeID] = set
	}
	set[ch] = struct{}{}
	b.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			set := b.subs[storeID]
			if set == nil {
				return
			}
			if _, exists := set[ch]; exists {
				delete(set, ch)
				close(ch)
			}
			if len(set) == 0 {
				delete(b.subs, storeID)
			}
		})
	}
	return ch, unsubscribe
}

func (b *inMemoryTableOrderBroker) Publish(storeID uuid.UUID, ev TableOrderEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	for ch := range b.subs[storeID] {
		select {
		case ch <- ev:
		default:
			// Drop if the client's buffer is full so a slow connection never blocks writes.
		}
	}
}

func (b *inMemoryTableOrderBroker) CloseAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for storeID, set := range b.subs {
		for ch := range set {
			close(ch)
		}
		delete(b.subs, storeID)
	}
}
