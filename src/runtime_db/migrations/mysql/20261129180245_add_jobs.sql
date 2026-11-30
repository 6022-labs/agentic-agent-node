-- +goose Up
-- create "jobs" table
CREATE TABLE `jobs` (
  `id` varchar(36) NOT NULL,
  `kind` varchar(64) NOT NULL,
  `state` varchar(16) NOT NULL,
  `run_after` datetime(3) NOT NULL,
  `input` longtext NOT NULL,
  `result` longtext NULL,
  `error` varchar(1024) NULL,
  `attempts` bigint NOT NULL,
  `cancel_requested` bool NOT NULL,
  `lease_id` varchar(36) NULL,
  `lease_until` datetime(3) NULL,
  `finished_at` datetime(3) NULL,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_jobs_claim` (`kind`, `state`, `run_after`),
  INDEX `idx_jobs_finished_at` (`finished_at`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

-- +goose Down
-- reverse: create "jobs" table
DROP TABLE `jobs`;
