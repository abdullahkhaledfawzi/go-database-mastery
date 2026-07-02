// SQL INJECTION PREVENTION — The Right Way
//
// This file demonstrates ALL techniques for preventing SQL injection in Go.
// Every query uses parameterized inputs — user data NEVER becomes part of SQL.

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// ============================================================
// TECHNIQUE 1: Parameterized Queries ($1, $2, $3...)
// ============================================================
// WHY THIS WORKS:
//   The database receives the query template and the values SEPARATELY.
//   The DB engine parses the query structure FIRST, then binds values.
//   User input can NEVER change the query's logic or structure.

func safeSearchUser(db *sql.DB, username string) ([]User, error) {
	// SAFE: $1 is a placeholder. The value is bound separately.
	query := "SELECT id, username, email, role FROM users WHERE username = $1"

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [PARAMETER]:  username = %q\n", username)

	rows, err := db.Query(query, username) // username is passed as a parameter
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 2: Prepared Statements
// ============================================================
// Prepared statements parse the query once and can be executed multiple
// times with different parameters. More efficient for repeated queries.

func safeSearchByRole(db *sql.DB, role string) ([]User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Prepare once
	stmt, err := db.PrepareContext(ctx, "SELECT id, username, email, role FROM users WHERE role = $1")
	if err != nil {
		return nil, fmt.Errorf("prepare error: %w", err)
	}
	defer stmt.Close()

	fmt.Printf("  [PREPARED STMT]: SELECT ... WHERE role = $1\n")
	fmt.Printf("  [PARAMETER]:     role = %q\n", role)

	// Execute with parameters
	rows, err := stmt.QueryContext(ctx, role)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 3: NEVER use fmt.Sprintf in queries
// ============================================================
// WRONG: fmt.Sprintf("SELECT ... WHERE id = %d", id)
//   → The value is embedded directly — vulnerable!
// RIGHT: Use $1 placeholder and pass value separately

func safeGetUserByID(db *sql.DB, id int) (*User, error) {
	var user User

	// ❌ WRONG — NEVER DO THIS:
	// query := fmt.Sprintf("SELECT id, username, email, role FROM users WHERE id = %d", id)

	// ✅ RIGHT — parameterized:
	query := "SELECT id, username, email, role FROM users WHERE id = $1"

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [PARAMETER]:  id = %d\n", id)

	err := db.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Email, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query error: %w", err)
	}
	return &user, nil
}

// ============================================================
// TECHNIQUE 4: Dynamic IN Clauses
// ============================================================
// Problem: PostgreSQL IN ($1, $2, $3) needs numbered placeholders.
// Solution: Generate placeholders dynamically from a slice.

func safeGetUsersByIDs(db *sql.DB, ids []int) ([]User, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	// Generate placeholders: $1, $2, $3, ...
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf("SELECT id, username, email, role FROM users WHERE id IN (%s)",
		strings.Join(placeholders, ","))

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [PARAMETERS]: ids = %v\n", ids)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 5: Dynamic WHERE Filters
// ============================================================
// Build WHERE clauses dynamically based on which filters are provided.
// Each filter gets its own numbered placeholder.

type UserFilter struct {
	Name    string
	Email   string
	Role    string
	MinID   int
	MaxID   int
}

func safeFilterUsers(db *sql.DB, filter UserFilter) ([]User, error) {
	var conditions []string
	var args []interface{}
	idx := 1 // placeholder counter

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("username = $%d", idx))
		args = append(args, filter.Name)
		idx++
	}
	if filter.Email != "" {
		conditions = append(conditions, fmt.Sprintf("email = $%d", idx))
		args = append(args, filter.Email)
		idx++
	}
	if filter.Role != "" {
		conditions = append(conditions, fmt.Sprintf("role = $%d", idx))
		args = append(args, filter.Role)
		idx++
	}
	if filter.MinID > 0 {
		conditions = append(conditions, fmt.Sprintf("id >= $%d", idx))
		args = append(args, filter.MinID)
		idx++
	}
	if filter.MaxID > 0 {
		conditions = append(conditions, fmt.Sprintf("id <= $%d", idx))
		args = append(args, filter.MaxID)
		idx++
	}

	if len(conditions) == 0 {
		return nil, fmt.Errorf("at least one filter condition is required")
	}

	query := "SELECT id, username, email, role FROM users WHERE " + strings.Join(conditions, " AND ")

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [PARAMETERS]: %v\n", args)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 6: Allowlist Column Names (for ORDER BY)
// ============================================================
// ORDER BY cannot use parameterized placeholders in most databases.
// SOLUTION: Allowlist valid column names and sort directions.

func safeSortedUsers(db *sql.DB, sortBy, sortDir string) ([]User, error) {
	// Allowlist of valid column names
	allowedColumns := map[string]bool{
		"id":         true,
		"username":   true,
		"email":      true,
		"role":       true,
		"created_at": true,
	}

	// Allowlist of valid sort directions
	allowedDirections := map[string]bool{
		"ASC":  true,
		"DESC": true,
	}

	// Default values
	if !allowedColumns[sortBy] {
		sortBy = "id" // safe default
	}
	if !allowedDirections[strings.ToUpper(sortDir)] {
		sortDir = "ASC" // safe default
	}

	// Column name is allowlisted — safe to embed in query
	query := fmt.Sprintf("SELECT id, username, email, role FROM users ORDER BY %s %s",
		sortBy, strings.ToUpper(sortDir))

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [VALIDATED]:  sortBy=%s (allowed), sortDir=%s (allowed)\n", sortBy, strings.ToUpper(sortDir))

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 7: Safe LIKE Queries
// ============================================================
// LIKE patterns also need escaping to prevent injection.

func safeSearchByEmail(db *sql.DB, emailPattern string) ([]User, error) {
	// Escape special LIKE characters
	escaped := strings.NewReplacer(
		"%", "\\%",
		"_", "\\_",
	).Replace(emailPattern)

	query := "SELECT id, username, email, role FROM users WHERE email LIKE $1"

	fmt.Printf("  [SAFE QUERY]: %s\n", query)
	fmt.Printf("  [PARAMETER]:  email = %q\n", "%"+escaped+"%")

	rows, err := db.Query(query, "%"+escaped+"%")
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

// ============================================================
// SUPPORTING TYPES
// ============================================================

type User struct {
	ID       int
	Username string
	Email    string
	Role     string
}

// ============================================================
// SETUP
// ============================================================

func setupDatabase(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(100) UNIQUE NOT NULL,
			email VARCHAR(255),
			role VARCHAR(50) DEFAULT 'user'
		)
	`)
	if err != nil {
		return fmt.Errorf("create table error: %w", err)
	}

	_, _ = db.Exec("DELETE FROM users")

	users := []struct {
		username, email, role string
	}{
		{"admin", "admin@company.com", "admin"},
		{"alice", "alice@example.com", "user"},
		{"bob", "bob@example.com", "user"},
		{"charlie", "charlie@test.com", "moderator"},
		{"diana", "diana@example.com", "admin"},
	}

	for _, u := range users {
		_, err := db.Exec(
			"INSERT INTO users (username, email, role) VALUES ($1, $2, $3)",
			u.username, u.email, u.role,
		)
		if err != nil {
			return fmt.Errorf("insert error: %w", err)
		}
	}

	fmt.Println("✓ Test database ready with 5 users")
	return nil
}

// ============================================================
// MAIN
// ============================================================

func main() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  SQL INJECTION PREVENTION — The Right Way")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/security_demo?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v\n"+
			"Make sure PostgreSQL is running and DATABASE_URL is set.", err)
	}

	fmt.Println("✓ Connected to PostgreSQL\n")

	if err := setupDatabase(db); err != nil {
		log.Fatalf("Setup error: %v", err)
	}

	// ─── Technique 1: Parameterized Queries ────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 1: Parameterized Queries")
	fmt.Println(strings.Repeat("-", 70))

	fmt.Println("\n  Safe search — even with injection attempt:")
	users, err := safeSearchUser(db, "admin")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		for _, u := range users {
			fmt.Printf("    → Found: %s (%s) — %s\n", u.Username, u.Email, u.Role)
		}
	}

	fmt.Println("\n  Injection attempt fails:")
	users, err = safeSearchUser(db, "' OR '1'='1")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d user(s) — injection BLOCKED\n", len(users))
	}

	// ─── Technique 2: Prepared Statements ──────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 2: Prepared Statements")
	fmt.Println(strings.Repeat("-", 70))

	users, err = safeSearchByRole(db, "admin")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d admin(s):\n", len(users))
		for _, u := range users {
			fmt.Printf("      • %s (%s)\n", u.Username, u.Email)
		}
	}

	// ─── Technique 3: No fmt.Sprintf ───────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 3: Safe ID Lookup (no fmt.Sprintf)")
	fmt.Println(strings.Repeat("-", 70))

	user, err := safeGetUserByID(db, 1)
	if err != nil {
		log.Printf("  Error: %v", err)
	} else if user != nil {
		fmt.Printf("    → User #1: %s (%s) — %s\n", user.Username, user.Email, user.Role)
	}

	// ─── Technique 4: Dynamic IN Clause ────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 4: Dynamic IN Clause")
	fmt.Println(strings.Repeat("-", 70))

	users, err = safeGetUsersByIDs(db, []int{1, 3, 5})
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d users with IDs [1, 3, 5]:\n", len(users))
		for _, u := range users {
			fmt.Printf("      • #%d: %s (%s)\n", u.ID, u.Username, u.Role)
		}
	}

	// ─── Technique 5: Dynamic WHERE Filters ────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 5: Dynamic WHERE Filters")
	fmt.Println(strings.Repeat("-", 70))

	filter := UserFilter{
		Role:  "admin",
		MinID: 1,
	}
	users, err = safeFilterUsers(db, filter)
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d admin(s) with ID >= 1:\n", len(users))
		for _, u := range users {
			fmt.Printf("      • #%d: %s\n", u.ID, u.Username)
		}
	}

	// ─── Technique 6: Allowlisted ORDER BY ─────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 6: Allowlisted ORDER BY Column")
	fmt.Println(strings.Repeat("-", 70))

	users, err = safeSortedUsers(db, "username", "DESC")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Println("    → Users sorted by username DESC:")
		for _, u := range users {
			fmt.Printf("      • %s\n", u.Username)
		}
	}

	fmt.Println("\n  Injection attempt on ORDER BY:")
	users, err = safeSortedUsers(db, "id; DROP TABLE users--", "ASC")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d users — invalid column defaulted to 'id'\n", len(users))
	}

	// ─── Technique 7: Safe LIKE ────────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 7: Safe LIKE Queries")
	fmt.Println(strings.Repeat("-", 70))

	users, err = safeSearchByEmail(db, "example.com")
	if err != nil {
		log.Printf("  Error: %v", err)
	} else {
		fmt.Printf("    → Found %d users with 'example.com' email:\n", len(users))
		for _, u := range users {
			fmt.Printf("      • %s: %s\n", u.Username, u.Email)
		}
	}

	// ─── Summary ───────────────────────────────────────────────
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("  PREVENTION SUMMARY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println(`
  ✅ ALWAYS use parameterized queries ($1, $2, $3)
  ✅ Use prepared statements for repeated queries
  ✅ NEVER use fmt.Sprintf to build queries
  ✅ Generate dynamic IN placeholders from slices
  ✅ Build WHERE clauses with numbered placeholders
  ✅ Allowlist column names for ORDER BY
  ✅ Escape LIKE special characters (% _)
  ✅ Validate input before it reaches the query layer`)
}
