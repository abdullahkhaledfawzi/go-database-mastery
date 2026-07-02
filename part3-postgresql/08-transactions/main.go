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
// 08-transactions: BEGIN/COMMIT/ROLLBACK, savepoints, account transfers
// ---------------------------------------------------------------------------

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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

	// Ensure test accounts exist with known balances
	setupTestAccounts(ctx, pool)

	// -----------------------------------------------------------------------
	// 1. Basic transaction pattern
	//    pool.Begin() -> defer tx.Rollback() -> tx.Exec() -> tx.Commit()
	//
	//    If tx.Commit() succeeds, the rollback is a no-op.
	//    If any error occurs before Commit, defer Rollback undoes everything.
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Basic transaction ===")
	tx, err := pool.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Begin failed: %v\n", err)
		os.Exit(1)
	}
	// Defer rollback — if Commit is called first, this is a no-op.
	// If any error occurs, this undoes all changes in the transaction.
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE accounts SET balance = balance - 100 WHERE name = 'Alice Checking'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}

	_, err = tx.Exec(ctx, `
		UPDATE accounts SET balance = balance + 100 WHERE name = 'Alice Savings'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}

	if err := tx.Commit(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Commit failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Transferred $100 from Checking to Savings (committed)")
	printBalances(ctx, pool)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 2. Transaction with error — automatic rollback
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. Transaction with error (rollback) ===")
	tx2, err := pool.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Begin failed: %v\n", err)
		os.Exit(1)
	}
	defer tx2.Rollback(ctx)

	// This update will succeed within the transaction
	_, err = tx2.Exec(ctx, `
		UPDATE accounts SET balance = balance - 500 WHERE name = 'Alice Savings'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}

	// Simulate an error (e.g., constraint violation, business logic failure)
	// We'll try to update a non-existent account to force an error
	_, err = tx2.Exec(ctx, `
		UPDATE accounts SET balance = balance + 500 WHERE name = 'NonExistentAccount'
	`)
	// This won't error (it just updates 0 rows), so let's simulate a real error:
	// We'll use a constraint violation instead
	_, err = tx2.Exec(ctx, `
		INSERT INTO accounts (user_id, name, balance)
		VALUES (9999, 'Invalid Account', 100)
	`) // user_id 9999 doesn't exist → foreign key violation

	if err != nil {
		fmt.Printf("  Expected error (foreign key violation): %v\n", err)
		fmt.Println("  Transaction will be rolled back automatically via defer")
	}
	// The deferred Rollback will undo the $500 deduction
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Account transfer function with proper error handling
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Account transfer function ===")
	err = transferMoney(ctx, pool, "Alice Checking", "Bob Checking", 200)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Transfer failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Transferred $200 from Alice Checking to Bob Checking")
	printBalances(ctx, pool)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Transfer with insufficient funds (should fail)
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Transfer with insufficient funds ===")
	err = transferMoney(ctx, pool, "Diana Checking", "Charlie Savings", 99999)
	if err != nil {
		fmt.Printf("  Transfer rejected: %v\n", err)
	}
	printBalances(ctx, pool)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 5. Savepoints — partial rollback within a transaction
	//    Savepoints let you undo part of a transaction without rolling
	//    back the entire thing.
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. Savepoints ===")
	tx3, err := pool.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Begin failed: %v\n", err)
		os.Exit(1)
	}
	defer tx3.Rollback(ctx)

	// First operation
	_, err = tx3.Exec(ctx, `
		UPDATE accounts SET balance = balance + 50 WHERE name = 'Charlie Savings'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Added $50 to Charlie Savings (in transaction)")

	// Create a savepoint
	_, err = tx3.Exec(ctx, `SAVEPOINT sp1`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Savepoint failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Created savepoint sp1")

	// Second operation (we'll undo this)
	_, err = tx3.Exec(ctx, `
		UPDATE accounts SET balance = balance + 1000 WHERE name = 'Charlie Savings'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Added $1000 to Charlie Savings (will be rolled back)")

	// Rollback to savepoint — undoes the $1000 but keeps the $50
	_, err = tx3.Exec(ctx, `ROLLBACK TO SAVEPOINT sp1`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Rollback to savepoint failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Rolled back to savepoint sp1 (undid the $1000)")

	// Release the savepoint (cleanup)
	_, err = tx3.Exec(ctx, `RELEASE SAVEPOINT sp1`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Release savepoint failed: %v\n", err)
		os.Exit(1)
	}

	// Commit the transaction (only the $50 persists)
	if err := tx3.Commit(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Commit failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Committed transaction (only +$50 persists)")
	printBalances(ctx, pool)

	// Cleanup
	cleanupTestAccounts(ctx, pool)
	fmt.Println("\nAll transaction patterns demonstrated.")
}

// transferMoney moves money between two accounts atomically.
// It checks the sender has enough funds before proceeding.
func transferMoney(ctx context.Context, pool *pgxpool.Pool, from, to string, amount float64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Check sender balance with FOR UPDATE lock
	// FOR UPDATE locks the row so no other transaction can modify it
	// until this transaction completes (prevents race conditions).
	var balance float64
	err = tx.QueryRow(ctx, `
		SELECT balance FROM accounts WHERE name = $1 FOR UPDATE
	`, from).Scan(&balance)
	if err != nil {
		return fmt.Errorf("get balance: %w", err)
	}

	if balance < amount {
		return fmt.Errorf("insufficient funds: %s has $%.2f, transfer requested $%.2f",
			from, balance, amount)
	}

	// Debit sender
	_, err = tx.Exec(ctx, `
		UPDATE accounts SET balance = balance - $1 WHERE name = $2
	`, amount, from)
	if err != nil {
		return fmt.Errorf("debit: %w", err)
	}

	// Credit receiver
	_, err = tx.Exec(ctx, `
		UPDATE accounts SET balance = balance + $1 WHERE name = $2
	`, amount, to)
	if err != nil {
		return fmt.Errorf("credit: %w", err)
	}

	return tx.Commit(ctx)
}

// printBalances prints all account balances.
func printBalances(ctx context.Context, pool *pgxpool.Pool) {
	rows, err := pool.Query(ctx, `SELECT name, balance FROM accounts ORDER BY name`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var balance float64
		rows.Scan(&name, &balance)
		fmt.Printf("    %-20s $%.2f\n", name, balance)
	}
}

// setupTestAccounts ensures test accounts exist.
func setupTestAccounts(ctx context.Context, pool *pgxpool.Pool) {
	pool.Exec(ctx, `
		INSERT INTO accounts (user_id, name, balance) VALUES
			(1, 'Alice Checking', 1000.00),
			(1, 'Alice Savings', 5000.00),
			(2, 'Bob Checking', 750.00),
			(3, 'Charlie Savings', 3200.00),
			(4, 'Diana Checking', 150.00)
		ON CONFLICT DO NOTHING
	`)
}

// cleanupTestAccounts removes test accounts.
func cleanupTestAccounts(ctx context.Context, pool *pgxpool.Pool) {
	pool.Exec(ctx, `
		DELETE FROM accounts WHERE name IN (
			'Alice Checking', 'Alice Savings', 'Bob Checking',
			'Charlie Savings', 'Diana Checking'
		)
	`)
}

// Ensure we use pgx directly for the SAVEPOINT syntax
var _ = pgx.Tx
