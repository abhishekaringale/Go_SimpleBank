-- Forward ("up") migration: creates initial Simple Bank schema.
-- golang-migrate tracks applied versions & `dirty` state in the `schema_migrations` table.

CREATE TABLE "accounts" (
  -- bigserial: auto-incrementing 64-bit integer (8-byte bigint) primary key
  "id" bigserial PRIMARY KEY,
  "owner" varchar NOT NULL,
  -- Money stored as bigint (integer units/cents) to avoid floating-point rounding bugs; real apps may use NUMERIC/DECIMAL
  "balance" bigint NOT NULL,
  "currency" varchar NOT NULL,
  -- timestamptz stores timezone-aware timestamps (prefer over plain timestamp); DEFAULT (now()) sets creation time in DB
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "entries" (
  "id" bigserial PRIMARY KEY,
  -- NOT NULL on foreign keys ensures every ledger entry belongs to a valid account (no orphan records)
  "account_id" bigint NOT NULL,
  "amount" bigint NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "transfers" (
  "id" bigserial PRIMARY KEY,
  "from_account_id" bigint NOT NULL,
  "to_account_id" bigint NOT NULL,
  "amount" bigint NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

-- Indexes speed up common lookups (trade-off: faster SELECTs, slightly slower INSERT/UPDATE + extra storage):
CREATE INDEX ON "accounts" ("owner");

CREATE INDEX ON "entries" ("account_id");

CREATE INDEX ON "transfers" ("from_account_id");

CREATE INDEX ON "transfers" ("to_account_id");

-- Composite index supports searching transfers between a specific pair (from_account_id, to_account_id)
CREATE INDEX ON "transfers" ("from_account_id", "to_account_id");

COMMENT ON COLUMN "entries"."amount" IS 'can be negative or positive';

COMMENT ON COLUMN "transfers"."amount" IS 'must be positive';

-- Foreign keys enforce referential integrity (1-to-many from accounts -> entries & transfers)
ALTER TABLE "entries" ADD FOREIGN KEY ("account_id") REFERENCES "accounts" ("id");

ALTER TABLE "transfers" ADD FOREIGN KEY ("from_account_id") REFERENCES "accounts" ("id");

ALTER TABLE "transfers" ADD FOREIGN KEY ("to_account_id") REFERENCES "accounts" ("id");