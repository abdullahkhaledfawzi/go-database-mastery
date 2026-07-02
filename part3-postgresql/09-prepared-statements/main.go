package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 09-prepared-statements: Prepare once, execute many times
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

	// -----------------------------------------------------------------------
	// 1. Simple query (no preparation)
	//    Each execution sends the full SQL text to the server.
	//    The server parses, plans, and executes every time.
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Simple query (no preparation) ===")
	for i := 1; i <= 3; i++ {
		var username string
		err = pool.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, i).Scan(&username)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  Iteration %d: username=%s\n", i, username)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 2. Prepared statement with PrepareContext
	//    The SQL is sent to the server once for preparation.
	//    Subsequent executions reuse the prepared plan — faster!
	//
	//    Why faster?
	//    - Parse: SQL text -> parse tree (done once)
	//    - Plan: parse tree -> execution plan (done once)
	//    - Execute: run the plan with parameters (done each time)
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. Prepared statement ===")
	stmt, err := pool.Prepare(ctx, "find_user_by_id", `SELECT id, username, email FROM users WHERE id = $1`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Prepare failed: %v\n", err)
		os.Exit(1)
	}
	// Deallocate when done — frees server resources
	defer pool.Exec(ctx, `DEALLOCATE find_user_by_id`)

	// Execute the prepared statement multiple times
	for i := 1; i <= 5; i++ {
		var id int
		var username, email string
		err = stmt.QueryRow(ctx, i).Scan(&id, &username, &email)
		if err != nil {
			fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  id=%d  username=%-10s  email=%s\n", id, username, email)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Prepared statement for INSERT
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Prepared INSERT ===")
	insertStmt, err := pool.Prepare(ctx, "insert_user", `
		INSERT INTO users (username, email, age)
		VALUES ($1, $2, $3)
		ON CONFLICT (username) DO NOTHING
		RETURNING id
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Prepare insert failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Exec(ctx, `DEALLOCATE insert_user`)

	newUsers := []struct {
		username string
		email    string
		age      int
	}{
		{"prep_user_1", "prep1@example.com", 22},
		{"prep_user_2", "prep2@example.com", 28},
		{"prep_user_3", "prep3@example.com", 35},
	}

	for _, u := range newUsers {
		var id int
		err = insertStmt.QueryRow(ctx, u.username, u.email, u.age).Scan(&id)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  Inserted %s with id=%d\n", u.username, id)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Prepared statement for UPDATE
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Prepared UPDATE with RETURNING ===")
	updateStmt, err := pool.Prepare(ctx, "update_user_age", `
		UPDATE users SET age = $1 WHERE username = $2
		RETURNING id, username, age
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Prepare update failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Exec(ctx, `DEALLOCATE update_user_age`)

	var id int
	var username string
	var age int
	err = updateStmt.QueryRow(ctx, 99, "prep_user_1").Scan(&id, &username, &age)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Updated: id=%d username=%s age=%d\n\n", id, username, age)

	// -----------------------------------------------------------------------
	// 5. Prepared statement for DELETE
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. Prepared DELETE ===")
	deleteStmt, err := pool.Prepare(ctx, "delete_user", `
		DELETE FROM users WHERE username = $1 RETURNING id, username
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Prepare delete failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Exec(ctx, `DEALLOCATE delete_user`)

	for _, name := range []string{"prep_user_1", "prep_user_2", "prep_user_3"} {
		var id int
		var uname string
		err = deleteStmt.QueryRow(ctx, name).Scan(&id, &uname)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Delete failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  Deleted: id=%d username=%s\n", id, uname)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 6. List prepared statements on the server
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. Server-side prepared statements ===")
	prows, err := pool.Query(ctx, `
		SELECT name, statement FROM pg_prepared_statements
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query pg_prepared_statests failed: %v\n", err)
		// This might fail if the connection doesn't have access
		fmt.Println("  (Could not query pg_prepared_statements)")
	} else {
		defer prows.Close()
		for prows.Next() {
			var name, statement string
			prows.Scan(&name, &statement)
			fmt.Printf("  %s: %s\n", name, statement)
		}
	}

	fmt.Println("\nWhen to use prepared statements:")
	fmt.Println("  - Same query executed many times with different parameters")
	fmt.Println("  - Performance-critical paths (reduced parse overhead)")
	fmt.Println("  - Protection against SQL injection (parameters are bound)")
	fmt.Println()
	fmt.Println("When NOT to use:")
	fmt.Println("  - One-off queries (preparation overhead isn't worth it)")
	fmt.Println("  - When connection pool is large (each connection holds its own prepared stmts)")
	fmt.Println("\nAll prepared statement patterns demonstrated.")
}
