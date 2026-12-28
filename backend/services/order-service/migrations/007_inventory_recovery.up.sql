ALTER TABLE order_coupon_releases ADD COLUMN reservation_id VARCHAR(64) NULL;
CREATE TABLE order_inventory_actions (
  order_id VARCHAR(64) PRIMARY KEY,
  reservation_id VARCHAR(64) NOT NULL,
  action ENUM('commit','cancel') NOT NULL,
  due_at DATETIME(6) NOT NULL,
  INDEX idx_inventory_due (due_at)
) ENGINE=InnoDB;
