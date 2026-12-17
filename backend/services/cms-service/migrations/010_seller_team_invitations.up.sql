-- Reconstruct the clean version 10 schema from the local MySQL schema dump.
ALTER TABLE seller_staff
  MODIFY COLUMN user_id VARCHAR(64) NULL,
  ADD COLUMN email VARCHAR(255) NULL AFTER user_id,
  ADD COLUMN full_name VARCHAR(255) NULL AFTER email,
  ADD COLUMN invite_token_hash CHAR(64) NULL AFTER invited_by,
  ADD COLUMN invite_expires_at TIMESTAMP(6) NULL AFTER invite_token_hash,
  ADD COLUMN invite_sent_at TIMESTAMP(6) NULL AFTER invite_expires_at,
  ADD COLUMN invite_delivery_status ENUM('queued','sent','failed') NULL AFTER invite_sent_at,
  ADD UNIQUE KEY uk_seller_staff_seller_email (seller_id, email),
  ADD UNIQUE KEY uk_seller_staff_invite_token (invite_token_hash),
  ADD KEY idx_seller_staff_invite_expiry (status, invite_expires_at);

CREATE TABLE `seller_team_invite_outbox` (
  `event_id` varchar(96) COLLATE utf8mb4_unicode_ci NOT NULL,
  `staff_id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `seller_id` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `token_hash` char(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `nonce` binary(12) DEFAULT NULL,
  `ciphertext` blob,
  `status` enum('pending','processing','retry','published','failed','cancelled','expired') COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
  `attempts` int unsigned NOT NULL DEFAULT '0',
  `next_attempt_at` timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `locked_at` timestamp(6) NULL DEFAULT NULL,
  `published_at` timestamp(6) NULL DEFAULT NULL,
  `created_at` timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` timestamp(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  PRIMARY KEY (`event_id`),
  KEY `idx_team_invite_outbox_due` (`status`,`next_attempt_at`),
  KEY `idx_team_invite_outbox_staff` (`staff_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
