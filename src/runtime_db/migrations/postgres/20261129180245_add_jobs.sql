-- +goose Up
-- create "jobs" table
CREATE TABLE "public"."jobs" (
  "id" character varying(36) NOT NULL,
  "kind" character varying(64) NOT NULL,
  "state" character varying(16) NOT NULL,
  "run_after" timestamptz NOT NULL,
  "input" text NOT NULL,
  "result" text NULL,
  "error" character varying(1024) NULL,
  "attempts" bigint NOT NULL,
  "cancel_requested" boolean NOT NULL,
  "lease_id" character varying(36) NULL,
  "lease_until" timestamptz NULL,
  "finished_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_jobs_claim" to table: "jobs"
CREATE INDEX "idx_jobs_claim" ON "public"."jobs" ("kind", "state", "run_after");
-- create index "idx_jobs_finished_at" to table: "jobs"
CREATE INDEX "idx_jobs_finished_at" ON "public"."jobs" ("finished_at");

-- +goose Down
-- reverse: create index "idx_jobs_finished_at" to table: "jobs"
DROP INDEX "public"."idx_jobs_finished_at";
-- reverse: create index "idx_jobs_claim" to table: "jobs"
DROP INDEX "public"."idx_jobs_claim";
-- reverse: create "jobs" table
DROP TABLE "public"."jobs";
