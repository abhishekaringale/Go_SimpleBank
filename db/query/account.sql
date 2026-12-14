-- sqlc query annotations: `-- name: <GoFuncName> <:one|:many|:exec>`
--   :one  -> returns (Model, error) using QueryRowContext
--   :many -> returns ([]Model, error) using QueryContext
--   :exec -> returns error only using ExecContext (no rows scanned)
--
-- $1, $2, $3 are parameterized query placeholders (prevents SQL injection via parameter binding).
-- sqlc convention: 1 input -> passed directly (e.g., id int64); 2+ inputs -> bundled into a *Params struct.

-- RETURNING * returns the inserted row (including DB-generated id & created_at) without a second SELECT.
-- name: CreateAccount :one
INSERT INTO accounts (
  owner,
  balance,
  currency
) VALUES (
  $1, $2, $3
) RETURNING *;

-- LIMIT 1 uses literal 1 (NOT $1, because $1 is positional input #1 = id).
-- name: GetAccount :one
SELECT * FROM accounts
WHERE id = $1 LIMIT 1;

-- FOR NO KEY UPDATE acquires a row lock for balance updates without blocking FK checks (avoids ShareLock deadlocks with INSERTs into entries/transfers).
-- name: GetAccountForUpdate :one
SELECT * FROM accounts
WHERE id = $1 LIMIT 1
FOR NO KEY UPDATE;

-- ORDER BY id ensures deterministic pagination when using LIMIT $1 OFFSET $2.
-- name: ListAccounts :many
SELECT * FROM accounts
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: UpdateAccount :one
UPDATE accounts
SET balance = $2
WHERE id = $1
RETURNING *;

-- Atomic single-query balance update (avoids separate SELECT + UPDATE).
-- sqlc.arg(...) sets clean Go field names (Amount, ID) instead of inferring from column position.
-- name: AddAccountBalance :one
UPDATE accounts
SET balance = balance + sqlc.arg(amount)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteAccount :exec
DELETE FROM accounts
WHERE id = $1;



