-- +goose Up
-- modify "jobs" table
ALTER TABLE "public"."jobs" ADD COLUMN "owner_id" character varying(128) NULL, ADD COLUMN "conversation_id" character varying(128) NULL;
-- create index "idx_jobs_owner" to table: "jobs"
CREATE INDEX "idx_jobs_owner" ON "public"."jobs" ("owner_id", "conversation_id", "created_at");

-- +goose Down
-- reverse: create index "idx_jobs_owner" to table: "jobs"
DROP INDEX "public"."idx_jobs_owner";
-- reverse: modify "jobs" table
ALTER TABLE "public"."jobs" DROP COLUMN "conversation_id", DROP COLUMN "owner_id";
