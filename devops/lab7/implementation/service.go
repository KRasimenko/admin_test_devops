package implementation

import (
	"context"
	"errors"
	"strings"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"

	"github.com/triddov/event-service/event"
)

type service struct {
	repository event.Repository
	logger     log.Logger
}

func NewService(repo event.Repository, logger log.Logger) event.Service {
	return &service{
		repository: repo,
		logger:     logger,
	}
}

func (s *service) Create(ctx context.Context, e event.Event) (string, error) {
	logger := log.With(s.logger, "method", "Create")

	if strings.TrimSpace(e.Title) == "" || e.TicketPrice < 0 || e.TicketsLeft < 0 {
		level.Warn(logger).Log("err", event.ErrInvalidArgument)
		return "", event.ErrInvalidArgument
	}

	e.ID = uuid.New().String()
	if err := s.repository.CreateEvent(ctx, e); err != nil {
		level.Error(logger).Log("err", err)
		return "", event.ErrCmdRepository
	}
	level.Info(logger).Log("id", e.ID, "title", e.Title)
	return e.ID, nil
}

func (s *service) GetByID(ctx context.Context, id string) (event.Event, error) {
	logger := log.With(s.logger, "method", "GetByID")

	e, err := s.repository.GetEventByID(ctx, id)
	if err != nil {
		level.Error(logger).Log("id", id, "err", err)
		return event.Event{}, event.ErrEventNotFound
	}
	return e, nil
}

func (s *service) BuyTicket(ctx context.Context, id string) error {
	logger := log.With(s.logger, "method", "BuyTicket")

	err := s.repository.DecrementTickets(ctx, id)
	switch {
	case err == nil:
		level.Info(logger).Log("id", id, "msg", "ticket sold")
		return nil
	case errors.Is(err, event.ErrEventNotFound), errors.Is(err, event.ErrSoldOut):
		level.Warn(logger).Log("id", id, "err", err)
		return err
	default:
		level.Error(logger).Log("id", id, "err", err)
		return event.ErrCmdRepository
	}
}
