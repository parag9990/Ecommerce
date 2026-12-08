package events

import (
	"context"
	"time"

	"product-service/internal/domain"
)

type ProductEventPublisher interface {
	Publish(ctx context.Context, topic string, envelope domain.EventEnvelope) error
}

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}

// BrokerPublishers acknowledges the outbox entry after every broker accepts it.
// A retry preserves the envelope event ID for consumer deduplication.
type BrokerPublishers []ProductEventPublisher

func (publishers BrokerPublishers) Publish(ctx context.Context, topic string, event domain.EventEnvelope) error {
	for _, publisher := range publishers {
		if err := publisher.Publish(ctx, topic, event); err != nil {
			return err
		}
	}
	return nil
}
