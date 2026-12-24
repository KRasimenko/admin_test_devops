package grpctransport

import (
	"context"
	"net"
	"testing"

	"github.com/go-kit/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/triddov/event-service/implementation"
	"github.com/triddov/event-service/pb"
	"github.com/triddov/event-service/repository"
	"github.com/triddov/event-service/transport"
)

func newTestClient(t *testing.T) pb.EventServiceClient {
	t.Helper()
	logger := log.NewNopLogger()
	svc := implementation.NewService(repository.NewMemoryRepository(), logger)

	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	pb.RegisterEventServiceServer(server, NewGRPCServer(transport.MakeEndpoints(svc), logger))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return pb.NewEventServiceClient(conn)
}

func TestGRPCFlow(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	created, err := client.Create(ctx, &pb.CreateRequest{Event: &pb.Event{
		Title: "Concert", Venue: "Hall", EventDate: 1798000000, TicketPrice: 2500, TicketsLeft: 1,
	}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := client.BuyTicket(ctx, &pb.BuyTicketRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("BuyTicket: %v", err)
	}

	got, err := client.GetByID(ctx, &pb.GetByIDRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.GetEvent().GetTitle() != "Concert" || got.GetEvent().GetTicketsLeft() != 0 {
		t.Errorf("unexpected event: %+v", got.GetEvent())
	}

	_, err = client.BuyTicket(ctx, &pb.BuyTicketRequest{Id: created.GetId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Errorf("BuyTicket on sold out event: code=%v, want FailedPrecondition", status.Code(err))
	}
}

func TestGRPCErrors(t *testing.T) {
	client := newTestClient(t)
	ctx := context.Background()

	_, err := client.GetByID(ctx, &pb.GetByIDRequest{Id: "unknown"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("GetByID: code=%v, want NotFound", status.Code(err))
	}

	_, err = client.Create(ctx, &pb.CreateRequest{Event: &pb.Event{Title: ""}})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("Create: code=%v, want InvalidArgument", status.Code(err))
	}
}
