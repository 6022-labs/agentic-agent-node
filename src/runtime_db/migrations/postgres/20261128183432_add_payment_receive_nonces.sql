-- +goose Up
-- create "payment_receive_nonces" table
CREATE TABLE "public"."payment_receive_nonces" (
  "payer" character varying(42) NOT NULL,
  "nonce" character varying(78) NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("payer", "nonce")
);
-- create index "idx_payment_receive_nonces_expires_at" to table: "payment_receive_nonces"
CREATE INDEX "idx_payment_receive_nonces_expires_at" ON "public"."payment_receive_nonces" ("expires_at");

-- +goose Down
-- reverse: create index "idx_payment_receive_nonces_expires_at" to table: "payment_receive_nonces"
DROP INDEX "public"."idx_payment_receive_nonces_expires_at";
-- reverse: create "payment_receive_nonces" table
DROP TABLE "public"."payment_receive_nonces";
