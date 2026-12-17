-- Check the v8 NOT NULL requirement before removing invitation data.
ALTER TABLE seller_staff
  MODIFY COLUMN user_id VARCHAR(64) NOT NULL,
  DROP INDEX uk_seller_staff_seller_email,
  DROP INDEX uk_seller_staff_invite_token,
  DROP INDEX idx_seller_staff_invite_expiry,
  DROP COLUMN email,
  DROP COLUMN full_name,
  DROP COLUMN invite_token_hash,
  DROP COLUMN invite_expires_at,
  DROP COLUMN invite_sent_at,
  DROP COLUMN invite_delivery_status;

DROP TABLE seller_team_invite_outbox;
