-- Retain each original redemption even when a cancellation returns its quota.
ALTER TABLE coupon_redemptions
  ADD COLUMN restored_at TIMESTAMP(6) NULL,
  ADD INDEX idx_coupon_active_user (coupon_id, restored_at, user_id);
