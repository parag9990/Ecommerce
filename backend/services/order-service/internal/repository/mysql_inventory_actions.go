package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"
)

type InventoryActions interface {
	ApplyInventory(ctx context.Context, order, reservation, action string) error
}

func (r *MySQLOrderRepository) SetInventoryActions(client InventoryActions) { r.inventory = client }

// A cancellation supersedes any pending commit. The conditional acknowledgement
// below prevents a slow commit response from deleting a newer cancellation.
func queueInventory(ctx context.Context, tx *sql.Tx, id, action string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO order_inventory_actions(order_id,reservation_id,action,due_at)
 SELECT order_id,inventory_reservation_id,?,UTC_TIMESTAMP(6) FROM orders
 WHERE order_id=? AND inventory_reservation_id IS NOT NULL AND inventory_reservation_id<>''
 ON DUPLICATE KEY UPDATE action=?, due_at=UTC_TIMESTAMP(6)`, action, id, action)
	return err
}

func (r *MySQLOrderRepository) deliverInventory(ctx context.Context, id string) error {
	var reservation, action string
	err := r.db.QueryRowContext(ctx, "SELECT reservation_id,action FROM order_inventory_actions WHERE order_id=?", id).Scan(&reservation, &action)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = r.db.ExecContext(ctx, "UPDATE order_inventory_actions SET due_at=UTC_TIMESTAMP(6)+INTERVAL 10 SECOND WHERE order_id=? AND action=?", id, action); err != nil {
		return err
	}
	if err = r.inventory.ApplyInventory(ctx, id, reservation, action); err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "DELETE FROM order_inventory_actions WHERE order_id=? AND action=?", id, action)
	return err
}

func (r *MySQLOrderRepository) flushInventory(ctx context.Context, id string) {
	if r.inventory == nil {
		return
	}
	call, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := r.deliverInventory(call, id); err != nil {
		slog.Warn("inventory action pending", "order_id", id, "error", err)
	}
}

func (r *MySQLOrderRepository) RunInventoryActions(ctx context.Context) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			rows, err := r.db.QueryContext(ctx, "SELECT order_id FROM order_inventory_actions WHERE due_at<=UTC_TIMESTAMP(6) ORDER BY due_at LIMIT 32")
			if err != nil {
				slog.Warn("load inventory actions", "error", err)
				continue
			}
			var ids []string
			for rows.Next() {
				var id string
				if err = rows.Scan(&id); err != nil {
					break
				}
				ids = append(ids, id)
			}
			cleanup.Close(rows)
			if err != nil || rows.Err() != nil {
				slog.Warn("inventory action scan interrupted")
			}
			for _, id := range ids {
				if ctx.Err() != nil {
					return
				}
				r.flushInventory(ctx, id)
			}
		}
	}
}
