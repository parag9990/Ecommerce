CREATE TABLE payment_order_outbox (
    event_id VARCHAR(64) PRIMARY KEY,
    payload JSON NOT NULL,
    due_at DATETIME(6) NOT NULL,
    attempts INT UNSIGNED NOT NULL DEFAULT 0,
    INDEX idx_order_delivery_due (due_at)
) ENGINE=InnoDB;
