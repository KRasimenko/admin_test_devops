package grpctransport

import (
	"context"
	"errors"

	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"github.com/go-kit/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/triddov/event-service/event"
	"github.com/triddov/event-service/pb"
	"github.com/triddov/event-service/transport"
)

type grpcServer struct {
	pb.UnimplementedEventServiceServer
	create    kitgrpc.Handler
	getByID   kitgrpc.Handler
	buyTicket kitgrpc.Handler
}

func NewGRPCServer(endpoints transport.Endpoints, logger log.Logger) pb.EventServiceServer {
	options := []kitgrpc.ServerOption{
		kitgrpc.ServerErrorLogger(logger),
	}

	return &grpcServer{
		create: kitgrpc.NewServer(
			endpoints.Create,
			decodeCreateRequest,
			encodeCreateResponse,
			options...,
		),
		getByID: kitgrpc.NewServer(
			endpoints.GetByID,
			decodeGetByIDRequest,
			encodeGetByIDResponse,
			options...,
		),
		buyTicket: kitgrpc.NewServer(
			endpoints.BuyTicket,
			decodeBuyTicketRequest,
			encodeBuyTicketResponse,
			options...,
		),
	}
}

func (s *grpcServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	_, resp, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CreateResponse), nil
}

func (s *grpcServer) GetByID(ctx context.Context, req *pb.GetByIDRequest) (*pb.GetByIDResponse, error) {
	_, resp, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.GetByIDResponse), nil
}

func (s *grpcServer) BuyTicket(ctx context.Context, req *pb.BuyTicketRequest) (*pb.BuyTicketResponse, error) {
	_, resp, err := s.buyTicket.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.BuyTicketResponse), nil
}

func decodeCreateRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.CreateRequest)
	e := req.GetEvent()
	return transport.CreateRequest{Event: event.Event{
		Title:       e.GetTitle(),
		Venue:       e.GetVenue(),
		EventDate:   e.GetEventDate(),
		TicketPrice: e.GetTicketPrice(),
		TicketsLeft: int(e.GetTicketsLeft()),
	}}, nil
}

func decodeGetByIDRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.GetByIDRequest)
	return transport.GetByIDRequest{ID: req.GetId()}, nil
}

func decodeBuyTicketRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.BuyTicketRequest)
	return transport.BuyTicketRequest{ID: req.GetId()}, nil
}

func encodeCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.CreateResponse)
	if resp.Err != nil {
		return nil, toStatus(resp.Err)
	}
	return &pb.CreateResponse{Id: resp.ID}, nil
}

func encodeGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.GetByIDResponse)
	if resp.Err != nil {
		return nil, toStatus(resp.Err)
	}
	e := resp.Event
	return &pb.GetByIDResponse{Event: &pb.Event{
		Id:          e.ID,
		Title:       e.Title,
		Venue:       e.Venue,
		EventDate:   e.EventDate,
		TicketPrice: e.TicketPrice,
		TicketsLeft: int32(e.TicketsLeft),
	}}, nil
}

func encodeBuyTicketResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.BuyTicketResponse)
	if resp.Err != nil {
		return nil, toStatus(resp.Err)
	}
	return &pb.BuyTicketResponse{Status: resp.Status}, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, event.ErrEventNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, event.ErrSoldOut):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, event.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
