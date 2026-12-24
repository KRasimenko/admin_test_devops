package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/triddov/event-service/event"
)

type CreateRequest struct {
	Event event.Event
}

type CreateResponse struct {
	ID  string `json:"id"`
	Err error  `json:"-"`
}

func (r CreateResponse) Failed() error { return r.Err }

type GetByIDRequest struct {
	ID string `json:"id"`
}

type GetByIDResponse struct {
	Event event.Event `json:"event"`
	Err   error       `json:"-"`
}

func (r GetByIDResponse) Failed() error { return r.Err }

type BuyTicketRequest struct {
	ID string `json:"id"`
}

type BuyTicketResponse struct {
	Status string `json:"status,omitempty"`
	Err    error  `json:"-"`
}

func (r BuyTicketResponse) Failed() error { return r.Err }

type Endpoints struct {
	Create    endpoint.Endpoint
	GetByID   endpoint.Endpoint
	BuyTicket endpoint.Endpoint
}

func MakeEndpoints(s event.Service) Endpoints {
	return Endpoints{
		Create:    makeCreateEndpoint(s),
		GetByID:   makeGetByIDEndpoint(s),
		BuyTicket: makeBuyTicketEndpoint(s),
	}
}

func makeCreateEndpoint(s event.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateRequest)
		id, err := s.Create(ctx, req.Event)
		return CreateResponse{ID: id, Err: err}, nil
	}
}

func makeGetByIDEndpoint(s event.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetByIDRequest)
		e, err := s.GetByID(ctx, req.ID)
		return GetByIDResponse{Event: e, Err: err}, nil
	}
}

func makeBuyTicketEndpoint(s event.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(BuyTicketRequest)
		if err := s.BuyTicket(ctx, req.ID); err != nil {
			return BuyTicketResponse{Err: err}, nil
		}
		return BuyTicketResponse{Status: "ticket purchased"}, nil
	}
}
