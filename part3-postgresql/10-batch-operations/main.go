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
// 10-batch-operations: pgx batch API and COPY for bulk loading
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
	// 1. pgx Batch API — multiple queries in a single round trip
	//    Instead of sending N queries one-by-one (N round trips),
	//    batch sends them all at once (1 round trip).
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Batch INSERT ===")
	start := time.Now()

	batch := &pgx.Batch{}
	for i := 0; i < 100; i++ {
		batch.Queue(`INSERT INTO users (username, email, age) VALUES ($1, $2, $3)`,
			fmt.Sprintf("batch_user_%d", i),
			fmt.Sprintf("batch%d@example.com", i),
			20+i%30,
		)
	}

	br := pool.SendBatch(ctx, batch)
	defer br.Close()

	var inserted int
	for i := 0; i < 100; i++ {
		tag, err := br.Exec()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Batch exec %d failed: %v\n", i, err)
			os.Exit(1)
		}
		if tag.RowsAffected() > 0 {
			inserted++
		}
	}
	fmt.Printf("  Batch inserted %d users in %v\n\n", inserted, time.Since(start))

	// -----------------------------------------------------------------------
	// 2. Batch SELECT — fetch multiple queries at once
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. Batch SELECT ===")
	start = time.Now()

	batch2 := &pgx.Batch{}
	batch2.Queue(`SELECT COUNT(*) FROM users WHERE username LIKE 'batch_user_%'`)
	batch2.Queue(`SELECT COUNT(*) FROM posts`)
	batch2.Queue(`SELECT COUNT(*) FROM comments`)

	br2 := pool.SendBatch(ctx, batch2)
	defer br2.Close()

	var userCount, postCount, commentCount int
	if err := br2.QueryRow().Scan(&userCount); err != nil {
		fmt.Fprintf(os.Stderr, "Batch query 0 failed: %v\n", err)
		os.Exit(1)
	}
	if err := br2.QueryRow().Scan(&postCount); err != nil {
		fmt.Fprintf(os.Stderr, "Batch query 1 failed: %v\n", err)
		os.Exit(1)
	}
	if err := br2.QueryRow().Scan(&commentCount); err != nil {
		fmt.Fprintf(os.Stderr, "Batch query 2 failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Users: %d, Posts: %d, Comments: %d (in %v)\n\n",
		userCount, postCount, commentCount, time.Since(start))

	// -----------------------------------------------------------------------
	// 3. Batch with mixed operations
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Batch with mixed operations ===")
	batch3 := &pgx.Batch{}
	batch3.Queue(`INSERT INTO users (username, email, age) VALUES ($1, $2, $3)`,
		"mixed_user", "mixed@example.com", 30)
	batch3.Queue(`SELECT id FROM users WHERE username = $1`, "mixed_user")
	batch3.Queue(`UPDATE users SET age = age + 1 WHERE username = $1`, "mixed_user")

	br3 := pool.SendBatch(ctx, batch3)
	defer br3.Close()

	// First: INSERT
	tag, err := br3.Exec()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Insert: %s\n", tag)

	// Second: SELECT (get the inserted id)
	var mixedID int
	if err := br3.QueryRow().Scan(&mixedID); err != nil {
		fmt.Fprintf(os.Stderr, "Select failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Selected id: %d\n", mixedID)

	// Third: UPDATE
	tag, err = br3.Exec()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Updated: %s\n\n", tag)

	// -----------------------------------------------------------------------
	// 4. COPY protocol for massive bulk loads
	//    COPY is the fastest way to load data into PostgreSQL.
	//    It uses the wire protocol (not SQL) and streams data directly.
	//
	//    Benchmark comparison (approximate):
	//    - Individual INSERTs:   ~1,000 rows/sec
	//    - Batch INSERTs:       ~10,000 rows/sec
	//    - COPY protocol:      ~100,000+ rows/sec
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. COPY for bulk insert ===")
	start = time.Now()

	// Generate test data
	rows := make([][]interface{}, 1000)
	for i := range rows {
		rows[i] = []interface{}{
			fmt.Sprintf("copy_user_%d", i),
			fmt.Sprintf("copy%d@example.com", i),
			18 + i%50,
		}
	}

	copyCount, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"users"},
		[]string{"username", "email", "age"},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CopyFrom failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  COPY inserted %d rows in %v\n\n", copyCount, time.Since(start))

	// -----------------------------------------------------------------------
	// 5. COPY with struct rows (using CopyFromSlice)
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. COPY with struct rows ===")
	start = time.Now()

	type CopyRow struct {
		Username string
		Email    string
		Age      int
	}

	structRows := make([]CopyRow, 500)
	for i := range structRows {
		structRows[i] = CopyRow{
			Username: fmt.Sprintf("struct_user_%d", i),
			Email:    fmt.Sprintf("struct%d@example.com", i),
			Age:      20 + i%40,
		}
	}

	// Convert to slice of slices for CopyFrom
	dataRows := make([][]interface{}, len(structRows))
	for i, r := range structRows {
		dataRows[i] = []interface{}{r.Username, r.Email, r.Age}
	}

	copyCount2, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"users"},
		[]string{"username", "email", "age"},
		pgx.CopyFromRows(dataRows),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CopyFrom failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  COPY inserted %d struct rows in %v\n\n", copyCount2, time.Since(start))

	// -----------------------------------------------------------------------
	// 6. Final count
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. Verification ===")
	var totalCount int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE username LIKE 'batch_user_%' OR username LIKE 'copy_user_%' OR username LIKE 'struct_user_%' OR username = 'mixed_user'`).Scan(&totalCount)
	fmt.Printf("  Total bulk-inserted users: %d\n", totalCount)

	// Cleanup batch/copy/struct users
	pool.Exec(ctx, `
		DELETE FROM users WHERE
			username LIKE 'batch_user_%' OR
			username LIKE 'copy_user_%' OR
			username LIKE 'struct_user_%' OR
			username = 'mixed_user'
	`)
	fmt.Println("  Cleaned up test data")

	fmt.Println("\nAll batch operation patterns demonstrated.")
}
