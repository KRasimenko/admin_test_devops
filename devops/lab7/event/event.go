package event

import "context"

type Event struct {
	ID          string  `json:"id,omitempty"`
	Title       string  `json:"title"`
	Venue       string  `json:"venue"`
	EventDate   int64   `json:"event_date"`
	TicketPrice float64 `json:"ticket_price"`
	TicketsLeft int     `json:"tickets_left"`
}

type Service interface {
	Create(ctx context.Context, event Event) (string, error)
	GetByID(ctx context.Context, id string) (Event, error)
	BuyTicket(ctx context.Context, id string) error
}

type Repository interface {
	CreateEvent(ctx context.Context, event Event) error
	GetEventByID(ctx context.Context, id string) (Event, error)
	DecrementTickets(ctx context.Context, id string) error
}
