-- +goose Up
-- modify "payment_receive_rule_prices" table
-- longtext cannot carry a DEFAULT, so existing rows are backfilled ("[]" = no collection) before NOT NULL.
ALTER TABLE `payment_receive_rule_prices` ADD COLUMN `collections` longtext NULL AFTER `address_patterns`;
UPDATE `payment_receive_rule_prices` SET `collections` = '[]' WHERE `collections` IS NULL;
ALTER TABLE `payment_receive_rule_prices` MODIFY COLUMN `collections` longtext NOT NULL;

-- +goose Down
-- reverse: modify "payment_receive_rule_prices" table
ALTER TABLE `payment_receive_rule_prices` DROP COLUMN `collections`;
