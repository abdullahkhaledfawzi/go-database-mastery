package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 05-update-delete: UPDATE/DELETE with RETURNING, rows affected, soft delete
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

	// Ensure we have a known user to work with
	pool.Exec(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ('test_user', 'test@example.com', 20)
		ON CONFLICT (username) DO NOTHING
	`)

	// -----------------------------------------------------------------------
	// 1. Basic UPDATE with Exec
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Basic UPDATE ===")
	tag, err := pool.Exec(ctx, `
		UPDATE users SET age = $1 WHERE username = $2
	`, 99, "test_user")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	// RowsAffected() returns the number of rows modified
	fmt.Printf("Updated %d row(s)\n\n", tag.RowsAffected())

	// -----------------------------------------------------------------------
	// 2. UPDATE with RETURNING — get the updated row back
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. UPDATE with RETURNING ===")
	var id int
	var username string
	var age int
	var email string
	err = pool.QueryRow(ctx, `
		UPDATE users SET age = age + 1, email = $1
		WHERE username = $2
		RETURNING id, username, email, age
	`, "test_updated@example.com", "test_user").Scan(&id, &username, &email, &age)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update with RETURNING failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Updated row: id=%d username=%s email=%s age=%d\n\n", id, username, email, age)

	// -----------------------------------------------------------------------
	// 3. DELETE with Exec + check rows affected
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. DELETE ===")
	tag, err = pool.Exec(ctx, `DELETE FROM users WHERE username = $1`, "test_user")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Delete failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Deleted %d row(s)\n\n", tag.RowsAffected())

	// -----------------------------------------------------------------------
	// 4. DELETE with RETURNING
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. DELETE with RETURNING ===")
	pool.Exec(ctx, `
		INSERT INTO users (username, email, age)
		VALUES ('delete_me', 'del@example.com', 50)
		ON CONFLICT (username) DO NOTHING
	`)
	var deletedID int
	var deletedUsername string
	err = pool.QueryRow(ctx, `
		DELETE FROM users WHERE username = $1
		RETURNING id, username
	`, "delete_me").Scan(&deletedID, &deletedUsername)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Delete with RETURNING failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Deleted: id=%d username=%s\n\n", deletedID, deletedUsername)

	// -----------------------------------------------------------------------
	// 5. Soft delete pattern
	//    Instead of actually deleting, mark the row as deleted.
	//    Add is_deleted BOOLEAN column and created_at/deleted_at timestamps.
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. Soft delete pattern ===")

	// Create a soft-delete demo table
	pool.Exec(ctx, `DROP TABLE IF EXISTS tasks`)
	pool.Exec(ctx, `
		CREATE TABLE tasks (
			id         SERIAL PRIMARY KEY,
			title      TEXT NOT NULL,
			is_deleted BOOLEAN DEFAULT false,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)
	`)
	pool.Exec(ctx, `INSERT INTO tasks (title) VALUES ('Buy groceries')`)
	pool.Exec(ctx, `INSERT INTO tasks (title) VALUES ('Write code')`)
	pool.Exec(ctx, `INSERT INTO tasks (title) VALUES ('Review PR')`)

	// Show all tasks (including soft-deleted)
	fmt.Println("  All tasks:")
	showTasks(ctx, pool, false)

	// Soft delete one task — set is_deleted = true and deleted_at = NOW()
	_, err = pool.Exec(ctx, `
		UPDATE tasks SET is_deleted = true, deleted_at = NOW()
		WHERE title = $1
	`, "Buy groceries")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Soft delete failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  After soft-deleting 'Buy groceries':")
	showTasks(ctx, pool, false)

	// Query only active (non-deleted) tasks
	fmt.Println("  Active tasks only:")
	showTasks(ctx, pool, true)

	// -----------------------------------------------------------------------
	// 6. Checking rows affected for conditional logic
	// -----------------------------------------------------------------------
	fmt.Println("\n=== 6. Rows affected for conditional logic ===")
	tag, err = pool.Exec(ctx, `
		UPDATE tasks SET is_deleted = false, deleted_at = NULL
		WHERE title = $1 AND is_deleted = true
	`, "Buy groceries")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Restore failed: %v\n", err)
		os.Exit(1)
	}
	if tag.RowsAffected() > 0 {
		fmt.Printf("  Restored %d task(s)\n", tag.RowsAffected())
	} else {
		fmt.Println("  No tasks were restored (nothing matched)")
	}

	// Cleanup
	pool.Exec(ctx, `DROP TABLE IF EXISTS tasks`)
	fmt.Println("\nAll UPDATE/DELETE patterns demonstrated.")
}

// showTasks is a helper to print tasks from the tasks table.
func showTasks(ctx context.Context, pool *pgxpool.Pool, activeOnly bool) {
	query := `SELECT id, title, is_deleted FROM tasks`
	if activeOnly {
		query += ` WHERE is_deleted = false`
	}
	query += ` ORDER BY id`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var title string
		var isDeleted bool
		rows.Scan(&id, &title, &isDeleted)
		fmt.Printf("    id=%d  title=%-20s  deleted=%v\n", id, title, isDeleted)
	}
}
