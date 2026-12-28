package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/ecommerce-platform/backend/services/auth-service/internal/domain"
)

func TestReserveSendPreservesCancellationAndRateLimitError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	repo := RedisOTPRateRepository{
		redis:  &RedisClient{addr: "127.0.0.1:6379"},
		pepper: "synthetic-test-only",
	}
	_, err := repo.ReserveSend(ctx, "login", "buyer@example.test", time.Now())
	for _, want := range []error{domain.ErrOTPRateLimitUnavailable, context.Canceled} {
		if !errors.Is(err, want) {
			t.Errorf("expected %v in error chain, got %v", want, err)
		}
	}
}
