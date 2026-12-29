-- +goose Up
-- create "access_grants" table
CREATE TABLE `access_grants` (
  `id` varchar(36) NOT NULL,
  `agent_id` varchar(36) NOT NULL,
  `kind` varchar(16) NOT NULL,
  `role` varchar(16) NOT NULL,
  `name` varchar(64) NOT NULL,
  `address` varchar(42) NULL,
  `key_hash` varchar(64) NULL,
  `key_prefix` varchar(16) NULL,
  `expires_at` datetime(3) NULL,
  `permissions` text NOT NULL,
  `created_by` varchar(128) NULL,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uq_access_grants_agent_role_address` (`agent_id`, `role`, `address`),
  UNIQUE INDEX `uq_access_grants_key_hash` (`key_hash`),
  CONSTRAINT `fk_access_grants_agent` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
-- backfill: the owner of a minted agent (a draft's owner is only whoever filled the form), then the agent's own wallet
INSERT INTO `access_grants` (`id`, `agent_id`, `kind`, `role`, `name`, `address`, `permissions`, `created_at`, `updated_at`)
SELECT UUID(), `agents`.`id`, 'wallet', 'owner', 'Owner', LOWER(`agents`.`owner`), '{}', NOW(3), NOW(3)
FROM `agents` JOIN `agent_registration_states` ON `agent_registration_states`.`agent_id` = `agents`.`id`
WHERE `agent_registration_states`.`mint_status` = 'confirmed' AND `agents`.`collection_token_id` IS NOT NULL AND `agents`.`owner` IS NOT NULL;
INSERT INTO `access_grants` (`id`, `agent_id`, `kind`, `role`, `name`, `address`, `permissions`, `created_at`, `updated_at`)
SELECT UUID(), `agents`.`id`, 'wallet', 'agent', 'Agent wallet', LOWER(`agent_addresses`.`address`), '{}', NOW(3), NOW(3)
FROM `agents` JOIN `agent_addresses` ON `agent_addresses`.`agent_id` = `agents`.`id`
WHERE `agent_addresses`.`type` = 'evm';

-- +goose Down
-- reverse: create "access_grants" table
DROP TABLE `access_grants`;
