-- +goose Up
-- add column "collections" to table: "payment_receive_rule_prices"
-- sqlite requires a default when adding a NOT NULL column; "[]" = no collection for existing rows.
ALTER TABLE `payment_receive_rule_prices` ADD COLUMN `collections` text NOT NULL DEFAULT '[]';

-- +goose Down
-- reverse: add column "collections" to table: "payment_receive_rule_prices"
ALTER TABLE `payment_receive_rule_prices` DROP COLUMN `collections`;
