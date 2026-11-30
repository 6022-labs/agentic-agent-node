-- +goose Up
-- create "jobs" table
CREATE TABLE `jobs` (
  `id` text NULL,
  `kind` text NOT NULL,
  `state` text NOT NULL,
  `run_after` datetime NOT NULL,
  `input` text NOT NULL,
  `result` text NULL,
  `error` text NULL,
  `attempts` integer NOT NULL,
  `cancel_requested` numeric NOT NULL,
  `lease_id` text NULL,
  `lease_until` datetime NULL,
  `finished_at` datetime NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
);
-- create index "idx_jobs_finished_at" to table: "jobs"
CREATE INDEX `idx_jobs_finished_at` ON `jobs` (`finished_at`);
-- create index "idx_jobs_claim" to table: "jobs"
CREATE INDEX `idx_jobs_claim` ON `jobs` (`kind`, `state`, `run_after`);

-- +goose Down
-- reverse: create index "idx_jobs_claim" to table: "jobs"
DROP INDEX `idx_jobs_claim`;
-- reverse: create index "idx_jobs_finished_at" to table: "jobs"
DROP INDEX `idx_jobs_finished_at`;
-- reverse: create "jobs" table
DROP TABLE `jobs`;
