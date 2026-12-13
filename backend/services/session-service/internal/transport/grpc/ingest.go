package grpctransport

import (
	"context"
	"errors"
	"time"

	"github.com/example/ecommerce-platform/backend/services/session-service/internal/domain"
	"github.com/example/ecommerce-platform/backend/services/session-service/internal/usecase"
	sessionv1 "github.com/parag/ecommerce/backend/shared/gen/go/ecommerce/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type eventIngester interface {
	IngestEvent(context.Context, usecase.IngestEventInput) (usecase.IngestEventOutput, error)
}

type Handler struct {
	sessionv1.UnimplementedSessionServiceServer
	Ingest eventIngester
}

func (h *Handler) IngestEvent(ctx context.Context, req *sessionv1.IngestEventRequest) (*sessionv1.IngestEventResponse, error) {
	at, err := time.Parse(time.RFC3339Nano, req.GetOccurredAt())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "occurred_at must be RFC3339")
	}
	props := make(map[string]any, len(req.GetMetadata())+2)
	for k, v := range req.GetMetadata() {
		props[k] = v
	}
	if req.GetProductId() != "" {
		props["product_id"] = req.GetProductId()
	}
	if req.GetCartId() != "" {
		props["cart_id"] = req.GetCartId()
	}
	// Keep the browser ID across visits. The session ID groups only this visit’s events.
	path := req.GetPageUrl()
	input := usecase.IngestEventInput{EventType: req.GetEventName(), AnonymousID: req.GetAnonymousId(), SessionID: req.GetSessionId(), OccurredAt: at.UTC(), Path: &path, Properties: props}
	// The gateway strips browser identity headers and forwards the verified claim.
	if ids := metadata.ValueFromIncomingContext(ctx, "x-user-id"); len(ids) == 1 && ids[0] != "" {
		input.UserID = &ids[0]
	}
	out, err := h.Ingest.IngestEvent(ctx, input)
	switch {
	case err == nil:
		return &sessionv1.IngestEventResponse{EventId: out.EventID, Accepted: out.Accepted}, nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return nil, status.FromContextError(err).Err()
	case errors.Is(err, usecase.ErrInvalidSessionInput), errors.Is(err, domain.ErrInvalidSessionEvent), errors.Is(err, domain.ErrInvalidSession):
		return nil, status.Error(codes.InvalidArgument, "invalid session event")
	case errors.Is(err, usecase.ErrIngestStorageUnavailable):
		return nil, status.Error(codes.Unavailable, "session storage unavailable")
	default:
		return nil, status.Error(codes.Internal, "session ingestion failed")
	}
}
