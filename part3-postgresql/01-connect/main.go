package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 01-connect: Connecting to PostgreSQL using pgxpool
// ---------------------------------------------------------------------------

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Build connection string — prefer env var, fallback to hardcoded default
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://postgres:secret@localhost:5432/go_db?sslmode=disable"
	}

	fmt.Println("Connecting to PostgreSQL...")
	fmt.Printf("DSN: %s\n\n", connString)

	// pgxpool.New creates a connection pool (not a single connection).
	// The pool manages multiple connections and handles reconnection automatically.
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create pool: %v\n", err)
		os.Exit(1)
	}
	// Always close the pool when done — releases all connections back to PostgreSQL.
	defer pool.Close()

	// Ping verifies the connection is alive. This actually sends a query to the server.
	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to ping database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully connected!")

	// Print pool statistics
	stats := pool.Stat()
	fmt.Printf("\nPool Stats:\n")
	fmt.Printf("  Total connections:   %d\n", stats.TotalConns())
	fmt.Printf("  Idle connections:    %d\n", stats.IdleConns())
	fmt.Printf("  Acquired connections: %d\n", stats.AcquiredConns())

	// Run a simple query to verify everything works
	var version string
	err = pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\nPostgreSQL version:\n  %s\n", version)
}
