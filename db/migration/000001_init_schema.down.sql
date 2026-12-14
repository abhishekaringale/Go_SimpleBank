-- Rollback ("down") migration: reverts init_schema.up.sql.
-- Drop child tables (entries, transfers) BEFORE accounts because they hold foreign keys referencing accounts.id.
-- IF EXISTS keeps rollbacks safe even if a table was already dropped.
DROP TABLE IF EXISTS entries;
DROP TABLE IF EXISTS transfers;
DROP TABLE IF EXISTS accounts;