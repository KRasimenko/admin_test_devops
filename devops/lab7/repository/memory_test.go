package repository

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/triddov/event-service/event"
)

func TestConcurrentDecrement(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	const tickets = 50
	const buyers = 80

	if err := repo.CreateEvent(ctx, event.Event{ID: "e1", Title: "Concert", TicketsLeft: tickets}); err != nil {
		t.Fatal(err)
	}

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		sold    int
		soldOut int
	)
	for i := 0; i < buyers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := repo.DecrementTickets(ctx, "e1")
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				sold++
			case errors.Is(err, event.ErrSoldOut):
				soldOut++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if sold != tickets || soldOut != buyers-tickets {
		t.Errorf("sold=%d soldOut=%d, want %d and %d", sold, soldOut, tickets, buyers-tickets)
	}

	e, err := repo.GetEventByID(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if e.TicketsLeft != 0 {
		t.Errorf("TicketsLeft = %d, want 0", e.TicketsLeft)
	}
}
