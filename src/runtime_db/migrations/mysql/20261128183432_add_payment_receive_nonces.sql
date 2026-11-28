-- +goose Up
-- create "payment_receive_nonces" table
CREATE TABLE `payment_receive_nonces` (
  `payer` varchar(42) NOT NULL,
  `nonce` varchar(78) NOT NULL,
  `expires_at` datetime(3) NOT NULL,
  `created_at` datetime(3) NOT NULL,
  PRIMARY KEY (`payer`, `nonce`),
  INDEX `idx_payment_receive_nonces_expires_at` (`expires_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

-- +goose Down
-- reverse: create "payment_receive_nonces" table
DROP TABLE `payment_receive_nonces`;
