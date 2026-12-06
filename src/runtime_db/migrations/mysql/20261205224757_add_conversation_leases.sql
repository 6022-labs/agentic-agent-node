-- +goose Up
-- modify "conversations" table
ALTER TABLE `conversations` ADD COLUMN `lease_id` varchar(36) NULL AFTER `name`, ADD COLUMN `lease_until` datetime(3) NULL AFTER `lease_id`;

-- +goose Down
-- reverse: modify "conversations" table
ALTER TABLE `conversations` DROP COLUMN `lease_until`, DROP COLUMN `lease_id`;
