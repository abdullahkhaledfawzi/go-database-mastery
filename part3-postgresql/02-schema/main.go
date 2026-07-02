package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 02-schema: Creating tables with CREATE TABLE, data types, and constraints
// ---------------------------------------------------------------------------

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

	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to ping: %v\n", err)
		os.Exit(1)
	}

	// ---- Drop tables if they exist (clean slate for demo) ----
	dropTables := []string{
		"DROP TABLE IF EXISTS comments CASCADE",
		"DROP TABLE IF EXISTS posts CASCADE",
		"DROP TABLE IF EXISTS users CASCADE",
	}
	for _, q := range dropTables {
		if _, err := pool.Exec(ctx, q); err != nil {
			fmt.Fprintf(os.Stderr, "Drop failed: %v\n", err)
			os.Exit(1)
		}
	}
	fmt.Println("Dropped existing tables.")

	// ---- CREATE TABLE users ----
	// Data types demonstrated:
	//   SERIAL      — auto-incrementing integer (shortcut for sequence + default)
	//   VARCHAR(N)  — variable-length string with max length
	//   TEXT        — unlimited length string
	//   TIMESTAMPTZ — timestamp with timezone (recommended over TIMESTAMP)
	//   BOOLEAN     — true/false
	//   JSONB       — binary JSON (indexed, queryable)
	//
	// Constraints demonstrated:
	//   PRIMARY KEY  — unique identifier, automatically NOT NULL + UNIQUE
	//   UNIQUE       — no duplicate values allowed
	//   NOT NULL     — column cannot be NULL
	//   DEFAULT      — value when none is provided
	_, err = pool.Exec(ctx, `
		CREATE TABLE users (
			id         SERIAL PRIMARY KEY,
			username   VARCHAR(50)  UNIQUE NOT NULL,
			email      VARCHAR(100) UNIQUE NOT NULL,
			age        INT DEFAULT 0,
			is_active  BOOLEAN DEFAULT true,
			metadata   JSONB DEFAULT '{}',
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Create users failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Created table: users")

	// ---- CREATE TABLE posts ----
	// Foreign key: user_id REFERENCES users(id)
	// ON DELETE SET NULL — if the referenced user is deleted, set user_id to NULL
	// TEXT[] — PostgreSQL array type (like a list of strings)
	_, err = pool.Exec(ctx, `
		CREATE TABLE posts (
			id         SERIAL PRIMARY KEY,
			user_id    INT REFERENCES users(id) ON DELETE SET NULL,
			title      VARCHAR(200) NOT NULL,
			content    TEXT,
			published  BOOLEAN DEFAULT false,
			tags       TEXT[] DEFAULT '{}',
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Create posts failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Created table: posts")

	// ---- CREATE TABLE comments ----
	// ON DELETE CASCADE — if the referenced post is deleted, delete this comment too
	_, err = pool.Exec(ctx, `
		CREATE TABLE comments (
			id         SERIAL PRIMARY KEY,
			post_id    INT REFERENCES posts(id) ON DELETE CASCADE,
			user_id    INT REFERENCES users(id) ON DELETE SET NULL,
			body       TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Create comments failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Created table: comments")

	// ---- Verify tables exist using information_schema ----
	rows, err := pool.Query(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'
		ORDER BY table_name
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	fmt.Println("\nTables in database:")
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  - %s\n", tableName)
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nSchema setup complete.")
}
