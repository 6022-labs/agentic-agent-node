-- +goose Up
-- modify "payment_receive_rule_prices" table
-- The default backfills existing rows ("[]" = no collection) and is dropped so the column matches the gorm model.
ALTER TABLE "public"."payment_receive_rule_prices" ADD COLUMN "collections" text NOT NULL DEFAULT '[]';
ALTER TABLE "public"."payment_receive_rule_prices" ALTER COLUMN "collections" DROP DEFAULT;

-- +goose Down
-- reverse: modify "payment_receive_rule_prices" table
ALTER TABLE "public"."payment_receive_rule_prices" DROP COLUMN "collections";
