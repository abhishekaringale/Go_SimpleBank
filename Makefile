# Makefile: Task runner for short command aliases (recipes MUST be indented with a real Tab, not spaces).

# Start a PostgreSQL 16 container:
#   --name postgres16 : container nickname
#   -p 5432:5432      : port mapping (host_port:container_port) bridging localhost to container network
#   -e POSTGRES_*     : env vars configuring superuser & password
#   -d                : detached mode (run in background)
#   postgres:16-alpine: lightweight Alpine Linux image
postgres:
	docker run --name postgres16 -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:16-alpine

# docker exec -it runs a command inside an already-running container (-i = interactive stdin, -t = TTY terminal).
createdb:
	docker exec -it postgres16 createdb --username=root --owner=root simple_bank

dropdb:
	docker exec -it postgres16 dropdb --username=root simple_bank

# Run forward / rollback SQL schema migrations via golang-migrate.
# sslmode=disable is required for local Docker Postgres (TLS/SSL is not enabled by default).
migrateup:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose up

migratedown:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose down

# Generate type-safe Go code in db/sqlc/ from SQL queries in db/query/ using sqlc.yaml.
sqlc:
	sqlc generate

test:
	go test -v -cover ./...

# Start the Gin HTTP API server locally (listens on 0.0.0.0:8080).
server:
	go run main.go

# .PHONY tells `make` these targets are command names (not filenames), so they always run even if a matching file exists.
.PHONY: postgres createdb dropdb migrateup migratedown sqlc test server