package grpctransport

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/example/ecommerce-platform/backend/services/session-service/internal/usecase"
	sessionv1 "github.com/parag/ecommerce/backend/shared/gen/go/ecommerce/session/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type recordingIngester struct{ inputs chan usecase.IngestEventInput }

func (r recordingIngester) IngestEvent(_ context.Context, in usecase.IngestEventInput) (usecase.IngestEventOutput, error) {
	r.inputs <- in
	return usecase.IngestEventOutput{Accepted: true, EventID: "event_test"}, nil
}

func TestIngestRPC(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	recorder := recordingIngester{make(chan usecase.IngestEventInput, 1)}
	sessionv1.RegisterSessionServiceServer(server, &Handler{Ingest: recorder})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		server.Stop()
		if err := <-done; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("serve: %v", err)
		}
	}()
	conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup.Close(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := sessionv1.NewSessionServiceClient(conn)
	req := &sessionv1.IngestEventRequest{EventName: "product_view", PageUrl: "/products/1", OccurredAt: time.Now().UTC().Format(time.RFC3339Nano), SessionId: "sess_test", AnonymousId: "anon_test", ProductId: "prod_1"}
	resp, err := client.IngestEvent(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	in := <-recorder.inputs
	if !resp.Accepted || resp.EventId != "event_test" || in.Properties["product_id"] != "prod_1" || in.SessionID != req.SessionId {
		t.Fatalf("unexpected response %v or input %+v", resp, in)
	}
	if in.UserID != nil {
		t.Fatal("anonymous event acquired a user ID")
	}
	if _, err := client.IngestEvent(metadata.AppendToOutgoingContext(ctx, "x-user-id", "user_123"), req); err != nil {
		t.Fatal(err)
	}
	if signedIn := <-recorder.inputs; signedIn.UserID == nil || *signedIn.UserID != "user_123" {
		t.Fatal("signed-in event lost its gateway identity")
	}
	req.OccurredAt = "bad"
	if _, err = client.IngestEvent(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid timestamp returned %v", err)
	}
}
