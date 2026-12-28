-- A restore may arrive before a timed-out redemption. Serialize both by order.
CREATE TABLE coupon_order_fences (
  order_id VARCHAR(64) PRIMARY KEY,
  user_id VARCHAR(64) NOT NULL,
  released BOOLEAN NOT NULL DEFAULT FALSE
) ENGINE=InnoDB;
