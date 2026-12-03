-- +goose Up
-- add column "owner_id" to table: "jobs"
ALTER TABLE `jobs` ADD COLUMN `owner_id` text NULL;
-- add column "conversation_id" to table: "jobs"
ALTER TABLE `jobs` ADD COLUMN `conversation_id` text NULL;
-- create index "idx_jobs_owner" to table: "jobs"
CREATE INDEX `idx_jobs_owner` ON `jobs` (`owner_id`, `conversation_id`, `created_at`);

-- +goose Down
-- reverse: create index "idx_jobs_owner" to table: "jobs"
DROP INDEX `idx_jobs_owner`;
-- reverse: add column "conversation_id" to table: "jobs"
ALTER TABLE `jobs` DROP COLUMN `conversation_id`;
-- reverse: add column "owner_id" to table: "jobs"
ALTER TABLE `jobs` DROP COLUMN `owner_id`;
