package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 03-insert: INSERT patterns — basic, RETURNING, errors, batch, COPY
// ---------------------------------------------------------------------------

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://postgres:secret@localhost:5432/go_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// -----------------------------------------------------------------------
	// 1. Basic INSERT with Exec and positional placeholders ($1, $2, ...)
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Basic INSERT ===")
	tag, err := pool.Exec(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ($1, $2, $3)
	`, "frank", "frank@example.com", 40)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Inserted %d row(s): %s\n\n", tag.RowsAffected(), tag.String())

	// -----------------------------------------------------------------------
	// 2. INSERT with RETURNING — get the generated id back in one round trip
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. INSERT ... RETURNING ===")
	var newID int
	err = pool.QueryRow(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ($1, $2, $3)
		RETURNING id
	`, "grace", "grace@example.com", 29).Scan(&newID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert with RETURNING failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Inserted user with id: %d\n\n", newID)

	// -----------------------------------------------------------------------
	// 3. RETURNING multiple columns
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. RETURNING multiple columns ===")
	var id int
	var username, email string
	var createdAt time.Time
	err = pool.QueryRow(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ($1, $2, $3)
		RETURNING id, username, email, created_at
	`, "hank", "hank@example.com", 45).Scan(&id, &username, &email, &createdAt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Inserted: id=%d username=%s email=%s created_at=%s\n\n",
		id, username, email, createdAt.Format(time.RFC3339))

	// -----------------------------------------------------------------------
	// 4. Handling duplicate key violations
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Duplicate key error handling ===")
	_, err = pool.Exec(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ($1, $2, $3)
	`, "alice", "alice@example.com", 30) // alice already exists
	if err != nil {
		// pgx wraps PostgreSQL errors — check for the unique_violation code (23505)
		fmt.Printf("Expected error: %v\n", err)
		fmt.Println("This is a duplicate key violation (code 23505)")
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 5. Batch insert with pgx batch API
	//    Batches multiple queries into a single round trip to the server.
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. Batch INSERT ===")
	batch := &pgx.Batch{}

	batch.Queue(`INSERT INTO users (username, email, age) VALUES ($1, $2, $3)`,
		"ivan", "ivan@example.com", 33)
	batch.Queue(`INSERT INTO users (username, email, age) VALUES ($1, $2, $3)`,
		"judy", "judy@example.com", 27)
	batch.Queue(`INSERT INTO users (username, email, age) VALUES ($1, $2, $3)`,
		"karl", "karl@example.com", 38)

	// Send the batch to the server
	br := pool.SendBatch(ctx, batch)
	defer br.Close()

	// Iterate through results — each Queue call produces one result
	for i := 0; i < 3; i++ {
		tag, err = br.Exec()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Batch exec %d failed: %v\n", i, err)
			os.Exit(1)
		}
		fmt.Printf("Batch result %d: %s\n", i, tag)
	}

	// Verify batch worked
	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	fmt.Printf("Total users after batch: %d\n\n", count)

	// -----------------------------------------------------------------------
	// 6. COPY protocol for massive bulk inserts
	//    COPY is much faster than individual INSERTs for large datasets.
	//    It uses the PostgreSQL COPY protocol (wire-level, not SQL).
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. COPY for bulk insert ===")

	rows := [][]interface{}{
		{"leo", "leo@example.com", 31},
		{"mia", "mia@example.com", 26},
		{"noah", "noah@example.com", 42},
		{"olivia", "olivia@example.com", 24},
		{"peter", "peter@example.com", 37},
	}

	// CopyFrom copies rows into the table using the PostgreSQL COPY protocol.
	// It is significantly faster than individual INSERTs for bulk data.
	copyCount, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"users"}, // table name
		[]string{"username", "email", "age"}, // column names
		pgx.CopyFromRows(rows),               // row iterator
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CopyFrom failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("COPY inserted %d rows\n", copyCount)

	// Final count
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	fmt.Printf("Total users: %d\n\n", count)

	fmt.Println("All INSERT patterns demonstrated.")
}
