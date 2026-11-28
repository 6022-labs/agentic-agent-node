-- +goose Up
-- create "payment_receive_nonces" table
CREATE TABLE `payment_receive_nonces` (
  `payer` text NOT NULL,
  `nonce` text NOT NULL,
  `expires_at` datetime NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`payer`, `nonce`)
);
-- create index "idx_payment_receive_nonces_expires_at" to table: "payment_receive_nonces"
CREATE INDEX `idx_payment_receive_nonces_expires_at` ON `payment_receive_nonces` (`expires_at`);

-- +goose Down
-- reverse: create index "idx_payment_receive_nonces_expires_at" to table: "payment_receive_nonces"
DROP INDEX `idx_payment_receive_nonces_expires_at`;
-- reverse: create "payment_receive_nonces" table
DROP TABLE `payment_receive_nonces`;
