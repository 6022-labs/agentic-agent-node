-- +goose Up
-- add column "lease_id" to table: "conversations"
ALTER TABLE `conversations` ADD COLUMN `lease_id` text NULL;
-- add column "lease_until" to table: "conversations"
ALTER TABLE `conversations` ADD COLUMN `lease_until` datetime NULL;

-- +goose Down
-- reverse: add column "lease_until" to table: "conversations"
ALTER TABLE `conversations` DROP COLUMN `lease_until`;
-- reverse: add column "lease_id" to table: "conversations"
ALTER TABLE `conversations` DROP COLUMN `lease_id`;
