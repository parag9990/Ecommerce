CREATE TABLE order_coupon_releases (
  order_id VARCHAR(64) PRIMARY KEY,
  user_id VARCHAR(64) NOT NULL,
  ready BOOLEAN NOT NULL DEFAULT FALSE,
  due_at DATETIME(6) NOT NULL,
  INDEX idx_coupon_release_due (due_at)
) ENGINE=InnoDB;
