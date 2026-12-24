package repository

import (
	"context"
	"sync"

	"github.com/triddov/event-service/event"
)

type memoryRepo struct {
	mu     sync.RWMutex
	events map[string]event.Event
}

func NewMemoryRepository() event.Repository {
	return &memoryRepo{
		events: make(map[string]event.Event),
	}
}

func (r *memoryRepo) CreateEvent(ctx context.Context, e event.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events[e.ID] = e
	return nil
}

func (r *memoryRepo) GetEventByID(ctx context.Context, id string) (event.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.events[id]
	if !ok {
		return event.Event{}, event.ErrEventNotFound
	}
	return e, nil
}

func (r *memoryRepo) DecrementTickets(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.events[id]
	if !ok {
		return event.ErrEventNotFound
	}
	if e.TicketsLeft <= 0 {
		return event.ErrSoldOut
	}
	e.TicketsLeft--
	r.events[id] = e
	return nil
}
