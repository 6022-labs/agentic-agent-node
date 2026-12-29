-- +goose Up
-- create "access_grants" table
CREATE TABLE "public"."access_grants" (
  "id" character varying(36) NOT NULL,
  "agent_id" character varying(36) NOT NULL,
  "kind" character varying(16) NOT NULL,
  "role" character varying(16) NOT NULL,
  "name" character varying(64) NOT NULL,
  "address" character varying(42) NULL,
  "key_hash" character varying(64) NULL,
  "key_prefix" character varying(16) NULL,
  "expires_at" timestamptz NULL,
  "permissions" text NOT NULL,
  "created_by" character varying(128) NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_access_grants_agent" FOREIGN KEY ("agent_id") REFERENCES "public"."agents" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "uq_access_grants_agent_role_address" to table: "access_grants"
CREATE UNIQUE INDEX "uq_access_grants_agent_role_address" ON "public"."access_grants" ("agent_id", "role", "address");
-- create index "uq_access_grants_key_hash" to table: "access_grants"
CREATE UNIQUE INDEX "uq_access_grants_key_hash" ON "public"."access_grants" ("key_hash");
-- backfill: the owner of a minted agent (a draft's owner is only whoever filled the form), then the agent's own wallet
INSERT INTO "public"."access_grants" ("id", "agent_id", "kind", "role", "name", "address", "permissions", "created_at", "updated_at")
SELECT md5(random()::text || clock_timestamp()::text || 'owner' || "agents"."id")::uuid::text, "agents"."id", 'wallet', 'owner', 'Owner', LOWER("agents"."owner"), '{}', NOW(), NOW()
FROM "public"."agents" JOIN "public"."agent_registration_states" ON "agent_registration_states"."agent_id" = "agents"."id"
WHERE "agent_registration_states"."mint_status" = 'confirmed' AND "agents"."collection_token_id" IS NOT NULL AND "agents"."owner" IS NOT NULL;
INSERT INTO "public"."access_grants" ("id", "agent_id", "kind", "role", "name", "address", "permissions", "created_at", "updated_at")
SELECT md5(random()::text || clock_timestamp()::text || 'agent' || "agents"."id")::uuid::text, "agents"."id", 'wallet', 'agent', 'Agent wallet', LOWER("agent_addresses"."address"), '{}', NOW(), NOW()
FROM "public"."agents" JOIN "public"."agent_addresses" ON "agent_addresses"."agent_id" = "agents"."id"
WHERE "agent_addresses"."type" = 'evm';

-- +goose Down
-- reverse: create index "uq_access_grants_key_hash" to table: "access_grants"
DROP INDEX "public"."uq_access_grants_key_hash";
-- reverse: create index "uq_access_grants_agent_role_address" to table: "access_grants"
DROP INDEX "public"."uq_access_grants_agent_role_address";
-- reverse: create "access_grants" table
DROP TABLE "public"."access_grants";
