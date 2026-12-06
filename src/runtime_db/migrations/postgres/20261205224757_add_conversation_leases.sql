-- +goose Up
-- modify "conversations" table
ALTER TABLE "public"."conversations" ADD COLUMN "lease_id" character varying(36) NULL, ADD COLUMN "lease_until" timestamptz NULL;

-- +goose Down
-- reverse: modify "conversations" table
ALTER TABLE "public"."conversations" DROP COLUMN "lease_until", DROP COLUMN "lease_id";
