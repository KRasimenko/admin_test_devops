package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kit/log"

	"github.com/triddov/event-service/event"
	"github.com/triddov/event-service/repository"
)

func newTestService() event.Service {
	return NewService(repository.NewMemoryRepository(), log.NewNopLogger())
}

func TestCreateAndGet(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	id, err := svc.Create(ctx, event.Event{Title: "Concert", Venue: "Hall", TicketPrice: 1000, TicketsLeft: 10})
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if id == "" {
		t.Fatal("Create: empty id")
	}

	got, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID: unexpected error: %v", err)
	}
	if got.Title != "Concert" || got.TicketsLeft != 10 {
		t.Errorf("GetByID: got %+v", got)
	}
}

func TestCreateInvalid(t *testing.T) {
	svc := newTestService()
	cases := []event.Event{
		{Title: "", TicketsLeft: 1},
		{Title: "A", TicketPrice: -1},
		{Title: "A", TicketsLeft: -5},
	}
	for _, c := range cases {
		if _, err := svc.Create(context.Background(), c); !errors.Is(err, event.ErrInvalidArgument) {
			t.Errorf("Create(%+v): expected ErrInvalidArgument, got %v", c, err)
		}
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetByID(context.Background(), "missing"); !errors.Is(err, event.ErrEventNotFound) {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}
}

func TestBuyTicket(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()
	id, _ := svc.Create(ctx, event.Event{Title: "Show", TicketsLeft: 2})

	for i := 0; i < 2; i++ {
		if err := svc.BuyTicket(ctx, id); err != nil {
			t.Fatalf("BuyTicket #%d: unexpected error: %v", i+1, err)
		}
	}
	if err := svc.BuyTicket(ctx, id); !errors.Is(err, event.ErrSoldOut) {
		t.Errorf("expected ErrSoldOut, got %v", err)
	}
	if err := svc.BuyTicket(ctx, "missing"); !errors.Is(err, event.ErrEventNotFound) {
		t.Errorf("expected ErrEventNotFound, got %v", err)
	}

	got, _ := svc.GetByID(ctx, id)
	if got.TicketsLeft != 0 {
		t.Errorf("expected 0 tickets left, got %d", got.TicketsLeft)
	}
}
