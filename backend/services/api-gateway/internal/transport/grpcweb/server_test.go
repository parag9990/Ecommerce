package grpcweb

import (
	"bytes"
	"context"
	"ecommerce/api-gateway/internal/clients"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	"ecommerce/api-gateway/internal/config"
	"ecommerce/api-gateway/internal/domain"

	"google.golang.org/grpc/test/bufconn"
)

func TestNewServerRejectsPolicyWithUnavailableDownstream(t *testing.T) {
	policy := domain.GRPCWebMethodPolicy{
		FullMethod: "/ecommerce.session.v1.SessionService/IngestEvent",
		Downstream: "missing",
		AuthMode:   domain.GRPCWebAuthPublic,
		Timeout:    time.Second,
	}
	listener := bufconn.Listen(1024 * 1024)
	defer func() {
		if err := listener.Close(); err != nil {
			t.Errorf("listener.Close: %v", err)
		}
	}()

	_, err := NewServer(context.Background(), ServerOptions{
		Config: config.GRPCWebConfig{
			MaxReceiveMsgBytes: 1024,
			MaxSendMsgBytes:    1024,
		},
		ServiceName: "api-gateway-test",
		Policies:    staticPolicyCatalog{policy: policy},
		Connections: testConnections{},
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Listener:    listener,
	})
	if err == nil || !strings.Contains(err.Error(), "unavailable downstream") {
		t.Fatalf("expected unavailable downstream error, got %v", err)
	}
}

func TestBrowserRequestReachesDownstream(t *testing.T) {
	const method = "/ecommerce.session.v1.SessionService/IngestEvent"
	const origin = "http://localhost:3000"
	conn, cleanup := startRawServer(t, func(_ any, stream grpc.ServerStream) error {
		message := &rawMessage{}
		if err := stream.RecvMsg(message); err != nil {
			return err
		}
		return stream.SendMsg(message)
	})
	defer cleanup()
	server, err := NewServer(context.Background(), ServerOptions{
		Config:      config.GRPCWebConfig{Address: "127.0.0.1:0", MaxReceiveMsgBytes: 1024, MaxSendMsgBytes: 1024},
		Policies:    staticPolicyCatalog{policy: domain.GRPCWebMethodPolicy{FullMethod: method, Downstream: "session", AuthMode: domain.GRPCWebAuthPublic, Timeout: time.Second}},
		Connections: testConnections{clients.DownstreamSession: conn}, AllowedOrigins: []string{origin}, Logger: slog.Default(),
	})
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve() }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		select {
		case err := <-served:
			if err != nil {
				t.Errorf("serve: %v", err)
			}
		case <-ctx.Done():
			t.Error("server did not stop")
		}
	}()
	url := "http://" + server.Address() + method
	pre, _ := http.NewRequest(http.MethodOptions, url, nil)
	pre.Header.Set("Origin", origin)
	pre.Header.Set("Access-Control-Request-Method", "POST")
	pre.Header.Set("Access-Control-Request-Headers", "content-type,x-grpc-web,x-request-id,x-session-id")
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(pre)
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("Access-Control-Allow-Origin") != origin || response.Header.Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("invalid preflight: %v", response.Header)
	}
	frame := []byte{0, 0, 0, 0, 2, 8, 1}
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(frame))
	req.Header.Set("Content-Type", "application/grpc-web+proto")
	req.Header.Set("Origin", origin)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("res.Body.Close: %v", err)
		}
	}()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 || !bytes.HasPrefix(body, frame) || !strings.Contains(strings.ToLower(string(body)), "grpc-status: 0") {
		t.Fatalf("unexpected grpc-web reply: %d %q", res.StatusCode, body)
	}
}
