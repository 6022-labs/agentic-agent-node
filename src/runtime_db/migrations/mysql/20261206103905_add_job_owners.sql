-- +goose Up
-- modify "jobs" table
ALTER TABLE `jobs` ADD COLUMN `owner_id` varchar(128) NULL AFTER `finished_at`, ADD COLUMN `conversation_id` varchar(128) NULL AFTER `owner_id`, ADD INDEX `idx_jobs_owner` (`owner_id`, `conversation_id`, `created_at`);

-- +goose Down
-- reverse: modify "jobs" table
ALTER TABLE `jobs` DROP INDEX `idx_jobs_owner`, DROP COLUMN `conversation_id`, DROP COLUMN `owner_id`;
