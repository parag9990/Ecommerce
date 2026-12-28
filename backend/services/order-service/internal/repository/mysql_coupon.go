package repository

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	"github.com/example/ecommerce-platform/backend/services/order-service/internal/domain"
	"github.com/example/ecommerce-platform/backend/services/order-service/internal/orderevents"
)

type CouponClient interface {
	Redeem(context.Context, domain.Order) error
	Restore(context.Context, string, string) error
}

func (r *MySQLOrderRepository) SetCouponClient(c CouponClient) { r.coupons = c }

// Mark ready before calling CMS. Once ready, a late checkout cannot consume
// the pending marker and commit. A committed checkout has no marker to claim.
func (r *MySQLOrderRepository) releaseCoupon(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := r.tryRelease(ctx, id); err != nil {
		slog.Warn("coupon restoration pending", "order_id", id, "error", err)
	}
}

func (r *MySQLOrderRepository) tryRelease(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "UPDATE order_coupon_releases SET ready=TRUE,due_at=UTC_TIMESTAMP(6)+INTERVAL 15 SECOND WHERE order_id=?", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	var user string
	var reservation sql.NullString
	if err := r.db.QueryRowContext(ctx, "SELECT user_id,reservation_id FROM order_coupon_releases WHERE order_id=?", id).Scan(&user, &reservation); err != nil {
		return err
	}
	if r.coupons == nil {
		return domain.ErrTemporarilyUnavailable
	}
	if err := r.coupons.Restore(ctx, id, user); err != nil {
		return err
	}
	if reservation.Valid && reservation.String != "" {
		if r.inventory == nil {
			return domain.ErrTemporarilyUnavailable
		}
		if err := r.inventory.ApplyInventory(ctx, id, reservation.String, "release"); err != nil {
			return err
		}
	}
	// A crash can bypass the checkout handler's MarkFailed. Only close the
	// unbound attempt recorded at preparation. Cancellation has no claim_id.
	// Keep the marker until this succeeds so both writes can safely replay.
	if _, err = r.db.ExecContext(ctx, `UPDATE order_idempotency_keys k
 JOIN order_coupon_releases r ON r.claim_id=k.id AND r.user_id=k.user_id
 SET k.status='failed'
 WHERE r.order_id=? AND r.ready=TRUE AND k.order_id IS NULL AND k.status='processing'`, id); err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "DELETE FROM order_coupon_releases WHERE order_id=? AND ready=TRUE", id)
	return err
}

func (r *MySQLOrderRepository) RunCouponReleases(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			rows, err := r.db.QueryContext(ctx, "SELECT order_id FROM order_coupon_releases WHERE due_at<=UTC_TIMESTAMP(6) ORDER BY due_at LIMIT 32")
			if err != nil {
				slog.Warn("read pending coupon releases", "error", err)
				continue
			}
			var ids []string
			for rows.Next() {
				var id string
				if err := rows.Scan(&id); err != nil {
					break
				}
				ids = append(ids, id)
			}
			cleanup.Close(rows)
			for _, id := range ids {
				if ctx.Err() != nil {
					return
				}
				r.releaseCoupon(id)
			}
		}
	}
}

func settleCoveredOrder(ctx context.Context, tx *sql.Tx, o domain.Order, trace string) error {
	from := domain.OrderStatusCreated
	h := domain.OrderStatusHistoryEntry{ID: "osh_free_" + o.OrderID, OrderID: o.OrderID, FromStatus: &from, ToStatus: domain.OrderStatusPaid, Reason: "coupon_covered", ActorType: domain.OrderStatusActorSystem, ActorID: "order-service", CreatedAt: o.InitialHistory.CreatedAt}
	event, err := orderevents.BuildOrderPaidEvent("evt_free_"+o.OrderID, trace, h.CreatedAt, o, h.ID)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE orders SET status='paid' WHERE order_id=? AND status='created' AND total_amount=0 AND payment_id IS NULL`, o.OrderID)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return domain.ErrInvalidOrderTotal
	}
	if err = insertStatusHistory(ctx, tx, h); err != nil {
		return err
	}
	return insertOutboxEvent(ctx, tx, event)
}
