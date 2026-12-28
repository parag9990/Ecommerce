package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/example/ecommerce-platform/backend/services/payment-service/internal/domain"
	"github.com/parag/ecommerce/backend/shared/platform/cleanup"
)

// OrderDelivery acknowledges only after the recipient accepts the event.
// Redelivery uses the original event ID, including after a lost HTTP response.
type OrderDelivery struct {
	DB        *sql.DB
	Publisher *HTTPPublisher
	Logger    *slog.Logger
}

func (d *OrderDelivery) Publish(ctx context.Context, topic string, event domain.PaymentDomainEvent) error {
	if err := d.Publisher.Publish(ctx, topic, event); err != nil {
		return err
	}
	if !event.IsOrderResult() {
		return nil
	}
	_, err := d.DB.ExecContext(ctx, "DELETE FROM payment_order_outbox WHERE event_id=?", event.EventID)
	return err
}

func (d *OrderDelivery) Run(ctx context.Context, topic string) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := d.drain(ctx, topic); err != nil {
				d.Logger.Warn("payment.outbox.read_failed", "error", err)
			}
		}
	}
}

func (d *OrderDelivery) drain(ctx context.Context, topic string) error {
	rows, err := d.DB.QueryContext(ctx, "SELECT event_id FROM payment_order_outbox WHERE due_at<=UTC_TIMESTAMP(6) ORDER BY due_at LIMIT 32")
	if err != nil {
		return err
	}
	defer cleanup.Close(rows)
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := d.retry(ctx, topic, id); err != nil {
			d.Logger.Warn("payment.outbox.delivery_pending", "event_id", id, "error", err)
		}
	}
	return nil
}

func (d *OrderDelivery) retry(ctx context.Context, topic, id string) error {
	// Only one worker can claim a due row. Recovery resumes after the lease if
	// the worker dies. Back off persistent conflicts to once per five minutes.
	result, err := d.DB.ExecContext(ctx, `UPDATE payment_order_outbox SET
 due_at=TIMESTAMPADD(SECOND, LEAST(300,10 << LEAST(attempts,5)),UTC_TIMESTAMP(6)),
 attempts=attempts+1 WHERE event_id=? AND due_at<=UTC_TIMESTAMP(6)`, id)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	var payload []byte
	if err := d.DB.QueryRowContext(ctx, "SELECT payload FROM payment_order_outbox WHERE event_id=?", id).Scan(&payload); err != nil {
		return err
	}
	var event domain.PaymentDomainEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}
	return d.Publish(ctx, topic, event)
}
