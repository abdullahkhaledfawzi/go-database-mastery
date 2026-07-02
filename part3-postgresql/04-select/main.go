package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 04-select: SELECT patterns — QueryRow, Query, NULLs, structs, filtering
// ---------------------------------------------------------------------------

// User mirrors the users table structure.
type User struct {
	ID        int
	Username  string
	Email     string
	Age       int
	IsActive  bool
	CreatedAt time.Time
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	// 1. QueryRow — fetch a single row
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. QueryRow for single row ===")
	var username string
	var email string
	err = pool.QueryRow(ctx,
		`SELECT username, email FROM users WHERE id = $1`, 1,
	).Scan(&username, &email)
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("User: %s <%s>\n\n", username, email)

	// -----------------------------------------------------------------------
	// 2. Query for multiple rows with rows.Next() loop
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. Query for multiple rows ===")
	rows, err := pool.Query(ctx, `SELECT id, username, email FROM users ORDER BY id`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close() // Always close rows when done

	// Iterate through results
	for rows.Next() {
		var id int
		var uname, uemail string
		if err := rows.Scan(&id, &uname, &uemail); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  id=%d  username=%-10s  email=%s\n", id, uname, uemail)
	}

	// IMPORTANT: Always check rows.Err() after the loop — it catches errors
	// that occurred during iteration (network issues, etc.)
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows iteration error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Handling NULL values with sql.NullString / sql.NullInt64
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Handling NULLs ===")

	// Create a table with nullable columns for demonstration
	pool.Exec(ctx, `DROP TABLE IF EXISTS null_demo`)
	pool.Exec(ctx, `
		CREATE TABLE null_demo (
			id    SERIAL PRIMARY KEY,
			name  TEXT,
			age   INT
		)
	`)
	pool.Exec(ctx, `INSERT INTO null_demo (name, age) VALUES ('Alice', NULL)`)
	pool.Exec(ctx, `INSERT INTO null_demo (name, age) VALUES (NULL, 30)`)
	pool.Exec(ctx, `INSERT INTO null_demo (name, age) VALUES (NULL, NULL)`)

	nrows, err := pool.Query(ctx, `SELECT name, age FROM null_demo ORDER BY id`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer nrows.Close()

	for nrows.Next() {
		// Use sql.Null types for nullable columns.
		// sql.NullString has fields: String, Valid (bool)
		// sql.NullInt64 has fields: Int64, Valid (bool)
		var name sql.NullString
		var age sql.NullInt64
		if err := nrows.Scan(&name, &age); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		if name.Valid {
			fmt.Printf("  name=%s", name.String)
		} else {
			fmt.Printf("  name=NULL")
		}
		if age.Valid {
			fmt.Printf("  age=%d\n", age.Int64)
		} else {
			fmt.Printf("  age=NULL\n")
		}
	}
	if err := nrows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Scanning into a struct
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Scan into struct ===")
	var user User
	err = pool.QueryRow(ctx,
		`SELECT id, username, email, age, is_active, created_at FROM users WHERE id = $1`, 1,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Age, &user.IsActive, &user.CreatedAt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Scan into struct failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  %+v\n\n", user)

	// -----------------------------------------------------------------------
	// 5. SELECT with WHERE clause
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. SELECT with WHERE ===")
	whereRows, err := pool.Query(ctx,
		`SELECT id, username, email FROM users WHERE age > $1 ORDER BY age`, 25,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer whereRows.Close()

	for whereRows.Next() {
		var id int
		var uname, uemail string
		whereRows.Scan(&id, &uname, &uemail)
		fmt.Printf("  id=%d  username=%-10s  email=%s\n", id, uname, uemail)
	}
	if err := whereRows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 6. SELECT with ORDER BY, LIMIT, OFFSET (pagination)
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. Pagination (LIMIT + OFFSET) ===")
	pageSize := 3
	pageOffset := 0
	pgRows, err := pool.Query(ctx,
		`SELECT id, username FROM users ORDER BY id LIMIT $1 OFFSET $2`,
		pageSize, pageOffset,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer pgRows.Close()

	fmt.Printf("  Page 1 (limit=%d, offset=%d):\n", pageSize, pageOffset)
	for pgRows.Next() {
		var id int
		var uname string
		pgRows.Scan(&id, &uname)
		fmt.Printf("    id=%d  username=%s\n", id, uname)
	}
	if err := pgRows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	// Page 2
	pgRows2, err := pool.Query(ctx,
		`SELECT id, username FROM users ORDER BY id LIMIT $1 OFFSET $2`,
		pageSize, pageSize,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer pgRows2.Close()

	fmt.Printf("  Page 2 (limit=%d, offset=%d):\n", pageSize, pageSize)
	for pgRows2.Next() {
		var id int
		var uname string
		pgRows2.Scan(&id, &uname)
		fmt.Printf("    id=%d  username=%s\n", id, uname)
	}
	if err := pgRows2.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	// Cleanup demo table
	pool.Exec(ctx, `DROP TABLE IF EXISTS null_demo`)
	fmt.Println("\nAll SELECT patterns demonstrated.")
}
