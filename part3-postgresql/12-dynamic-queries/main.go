package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 12-dynamic-queries: Building WHERE clauses dynamically with user input
// ---------------------------------------------------------------------------

// SearchFilter represents optional search criteria for users.
type SearchFilter struct {
	Username string // optional: filter by username (partial match)
	Email    string // optional: filter by email (partial match)
	MinAge   *int   // optional: minimum age (pointer to distinguish 0 from unset)
	IsActive *bool  // optional: filter by active status
}

// SearchResult represents a single user row.
type SearchResult struct {
	ID       int
	Username string
	Email    string
	Age      int
	IsActive bool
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
	// 1. Dynamic WHERE clause builder
	//    We build the query string and args slice dynamically based on
	//    which filters are provided. Placeholders are numbered $1, $2, etc.
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. Dynamic WHERE clause ===")

	// Example 1: Search by username only
	filter1 := SearchFilter{Username: "alice"}
	results, err := searchUsers(ctx, pool, filter1, "username", "ASC")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Filter: username=%q\n", filter1.Username)
	printResults(results)
	fmt.Println()

	// Example 2: Search by email and min_age
	minAge := 25
	filter2 := SearchFilter{Email: "example", MinAge: &minAge}
	results, err = searchUsers(ctx, pool, filter2, "age", "DESC")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Filter: email=%q min_age=%d\n", filter2.Email, minAge)
	printResults(results)
	fmt.Println()

	// Example 3: Search with no filters (return all)
	filter3 := SearchFilter{}
	results, err = searchUsers(ctx, pool, filter3, "id", "ASC")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Filter: (none — all users)")
	printResults(results)
	fmt.Println()

	// Example 4: Search by is_active
	active := true
	filter4 := SearchFilter{IsActive: &active}
	results, err = searchUsers(ctx, pool, filter4, "username", "ASC")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Filter: is_active=%v\n", active)
	printResults(results)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 2. Dynamic ORDER BY with allowlisted columns
	//    NEVER concatenate user input directly into ORDER BY!
	//    Use an allowlist of permitted column names.
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. Dynamic ORDER BY with allowlist ===")

	// Valid column names for ORDER BY
	allowedColumns := map[string]bool{
		"id":        true,
		"username":  true,
		"email":     true,
		"age":       true,
		"is_active": true,
		"created_at": true,
	}

	testColumns := []string{"username", "age", "evil_column; DROP TABLE users--", "email"}
	for _, col := range testColumns {
		if allowedColumns[col] {
			fmt.Printf("  Column %q is ALLOWED\n", col)
		} else {
			fmt.Printf("  Column %q is BLOCKED (not in allowlist)\n", col)
		}
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Dynamic pagination
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Dynamic pagination ===")
	page1, err := searchUsersPaginated(ctx, pool, SearchFilter{}, "username", "ASC", 1, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Page 1 (limit=3):")
	printResults(page1)

	page2, err := searchUsersPaginated(ctx, pool, SearchFilter{}, "username", "ASC", 2, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Search failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Page 2 (limit=3):")
	printResults(page2)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Dynamic UPDATE with only provided fields
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Dynamic UPDATE (partial fields) ===")
	updates := map[string]interface{}{
		"email": "updated@example.com",
		"age":   99,
	}
	err = dynamicUpdate(ctx, pool, "alice", updates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Dynamic update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Updated alice with dynamic fields")

	// Verify
	var username, email string
	var age int
	pool.QueryRow(ctx, `SELECT username, email, age FROM users WHERE username = 'alice'`).
		Scan(&username, &email, &age)
	fmt.Printf("  Result: username=%s email=%s age=%d\n", username, email, age)

	// Restore alice
	pool.Exec(ctx, `UPDATE users SET email = 'alice@example.com', age = 30 WHERE username = 'alice'`)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 5. SQL injection prevention demonstration
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. SQL injection prevention ===")
	fmt.Println("  WRONG: Never do this:")
	fmt.Println(`    query := "SELECT * FROM users WHERE username = '" + userInput + "'"`)
	fmt.Println()
	fmt.Println("  RIGHT: Always use parameterized queries:")
	fmt.Println(`    query := "SELECT * FROM users WHERE username = $1"`)
	fmt.Println(`    pool.Query(ctx, query, userInput)`)
	fmt.Println()
	fmt.Println("  RIGHT for ORDER BY: Use an allowlist:")
	fmt.Println(`    allowed := map[string]bool{"username": true, "email": true}`)
	fmt.Println(`    if allowed[col] { query += " ORDER BY " + col }`)

	fmt.Println("\nAll dynamic query patterns demonstrated.")
}

// searchUsers builds and executes a dynamic query based on the provided filter.
// It safely constructs WHERE clauses with numbered placeholders ($1, $2, ...).
func searchUsers(ctx context.Context, pool *pgxpool.Pool, filter SearchFilter, orderColumn, orderDir string) ([]SearchResult, error) {
	// Allowlisted ORDER BY columns
	allowedColumns := map[string]bool{
		"id": true, "username": true, "email": true,
		"age": true, "is_active": true, "created_at": true,
	}
	if !allowedColumns[orderColumn] {
		orderColumn = "id"
	}
	if orderDir != "ASC" && orderDir != "DESC" {
		orderDir = "ASC"
	}

	// Build WHERE clause dynamically
	var conditions []string
	var args []interface{}
	argIndex := 1 // PostgreSQL placeholders start at $1

	if filter.Username != "" {
		conditions = append(conditions, fmt.Sprintf("username ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Username+"%")
		argIndex++
	}

	if filter.Email != "" {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Email+"%")
		argIndex++
	}

	if filter.MinAge != nil {
		conditions = append(conditions, fmt.Sprintf("age >= $%d", argIndex))
		args = append(args, *filter.MinAge)
		argIndex++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	// Build final query
	query := "SELECT id, username, email, age, is_active FROM users"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += fmt.Sprintf(" ORDER BY %s %s", orderColumn, orderDir)

	// Execute query
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ID, &r.Username, &r.Email, &r.Age, &r.IsActive); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}

	return results, nil
}

// searchUsersPaginated adds LIMIT/OFFSET pagination to the dynamic search.
func searchUsersPaginated(ctx context.Context, pool *pgxpool.Pool, filter SearchFilter, orderColumn, orderDir string, page, pageSize int) ([]SearchResult, error) {
	allowedColumns := map[string]bool{
		"id": true, "username": true, "email": true,
		"age": true, "is_active": true, "created_at": true,
	}
	if !allowedColumns[orderColumn] {
		orderColumn = "id"
	}
	if orderDir != "ASC" && orderDir != "DESC" {
		orderDir = "ASC"
	}

	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.Username != "" {
		conditions = append(conditions, fmt.Sprintf("username ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Username+"%")
		argIndex++
	}
	if filter.Email != "" {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Email+"%")
		argIndex++
	}

	query := "SELECT id, username, email, age, is_active FROM users"
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += fmt.Sprintf(" ORDER BY %s %s", orderColumn, orderDir)
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)

	offset := (page - 1) * pageSize
	args = append(args, pageSize, offset)

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ID, &r.Username, &r.Email, &r.Age, &r.IsActive); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

// dynamicUpdate builds an UPDATE query with only the fields provided.
func dynamicUpdate(ctx context.Context, pool *pgxpool.Pool, username string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	// Allowlisted columns that can be updated
	allowedColumns := map[string]bool{
		"email": true, "age": true, "is_active": true,
	}

	var setClauses []string
	var args []interface{}
	argIndex := 1

	for col, val := range updates {
		if !allowedColumns[col] {
			fmt.Printf("  Skipping column %q (not in allowlist)\n", col)
			continue
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, argIndex))
		args = append(args, val)
		argIndex++
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf("UPDATE users SET %s WHERE username = $%d",
		strings.Join(setClauses, ", "), argIndex)
	args = append(args, username)

	tag, err := pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	fmt.Printf("  Updated %d row(s)\n", tag.RowsAffected())
	return nil
}

// printResults prints a slice of SearchResult.
func printResults(results []SearchResult) {
	if len(results) == 0 {
		fmt.Println("  (no results)")
		return
	}
	for _, r := range results {
		fmt.Printf("  id=%-3d  %-12s  %-25s  age=%-3d  active=%v\n",
			r.ID, r.Username, r.Email, r.Age, r.IsActive)
	}
}
