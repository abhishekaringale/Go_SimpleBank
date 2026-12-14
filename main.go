package main

import (
	"database/sql"
	"log"

	"github.com/abhishekaringale/simplebank/api"
	db "github.com/abhishekaringale/simplebank/db/sqlc"
	// Blank import runs lib/pq's init() to register the "postgres" driver with database/sql.
	_ "github.com/lib/pq"
)

const (
	dbDriver = "postgres"
	dbSource = "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable"
	// 0.0.0.0 binds all network interfaces (required inside Docker/WSL2; 127.0.0.1 only binds loopback).
	serverAddress = "0.0.0.0:8080"
)

func main() {
	// sql.Open initializes a connection pool (*sql.DB) safely shared across concurrent HTTP requests.
	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	store := db.NewStore(conn)
	server := api.NewServer(store)

	err = server.Start(serverAddress)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}
