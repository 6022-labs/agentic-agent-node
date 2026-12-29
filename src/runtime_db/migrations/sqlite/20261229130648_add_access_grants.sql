-- +goose Up
-- create "access_grants" table
CREATE TABLE `access_grants` (
  `id` text NULL,
  `agent_id` text NOT NULL,
  `kind` text NOT NULL,
  `role` text NOT NULL,
  `name` text NOT NULL,
  `address` text NULL,
  `key_hash` text NULL,
  `key_prefix` text NULL,
  `expires_at` datetime NULL,
  `permissions` text NOT NULL,
  `created_by` text NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_access_grants_agent` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "uq_access_grants_key_hash" to table: "access_grants"
CREATE UNIQUE INDEX `uq_access_grants_key_hash` ON `access_grants` (`key_hash`);
-- create index "uq_access_grants_agent_role_address" to table: "access_grants"
CREATE UNIQUE INDEX `uq_access_grants_agent_role_address` ON `access_grants` (`agent_id`, `role`, `address`);
-- backfill: the owner of a minted agent (a draft's owner is only whoever filled the form), then the agent's own wallet
INSERT INTO `access_grants` (`id`, `agent_id`, `kind`, `role`, `name`, `address`, `permissions`, `created_at`, `updated_at`)
SELECT lower(hex(randomblob(4))) || '-' || lower(hex(randomblob(2))) || '-4' || substr(lower(hex(randomblob(2))), 2) || '-'
         || substr('89ab', 1 + (abs(random()) % 4), 1) || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))), `agents`.`id`, 'wallet', 'owner', 'Owner', LOWER(`agents`.`owner`), '{}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM `agents` JOIN `agent_registration_states` ON `agent_registration_states`.`agent_id` = `agents`.`id`
WHERE `agent_registration_states`.`mint_status` = 'confirmed' AND `agents`.`collection_token_id` IS NOT NULL AND `agents`.`owner` IS NOT NULL;
INSERT INTO `access_grants` (`id`, `agent_id`, `kind`, `role`, `name`, `address`, `permissions`, `created_at`, `updated_at`)
SELECT lower(hex(randomblob(4))) || '-' || lower(hex(randomblob(2))) || '-4' || substr(lower(hex(randomblob(2))), 2) || '-'
         || substr('89ab', 1 + (abs(random()) % 4), 1) || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))), `agents`.`id`, 'wallet', 'agent', 'Agent wallet', LOWER(`agent_addresses`.`address`), '{}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM `agents` JOIN `agent_addresses` ON `agent_addresses`.`agent_id` = `agents`.`id`
WHERE `agent_addresses`.`type` = 'evm';

-- +goose Down
-- reverse: create index "uq_access_grants_agent_role_address" to table: "access_grants"
DROP INDEX `uq_access_grants_agent_role_address`;
-- reverse: create index "uq_access_grants_key_hash" to table: "access_grants"
DROP INDEX `uq_access_grants_key_hash`;
-- reverse: create "access_grants" table
DROP TABLE `access_grants`;
