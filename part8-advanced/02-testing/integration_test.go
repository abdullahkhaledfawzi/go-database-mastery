package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestIntegrationPostgresUserRepository runs tests against a real PostgreSQL
// instance in a Docker container. This catches issues that unit tests with
// mocks cannot: SQL syntax errors, constraint violations, race conditions.
//
// Install testcontainers: go get github.com/testcontainers/testcontainers-go
func TestIntegrationPostgresUserRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Start a PostgreSQL container
	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "testdb",
			"POSTGRES_USER":     "postgres",
			"POSTGRES_PASSWORD": "password",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to start container: %v", err)
	}
	defer container.Terminate(ctx)

	// Get the mapped host and port
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("Failed to get mapped port: %v", err)
	}

	dsn := fmt.Sprintf("postgres://postgres:password@%s:%s/testdb?sslmode=disable", host, port.Port())

	// Wait for database to be ready
	db, err := waitForDB(dsn, 30)
	if err != nil {
		t.Fatalf("Database not ready: %v", err)
	}
	defer db.Close()

	// Run schema setup (in real code, run your migrations here)
	if err := setupSchema(db); err != nil {
		t.Fatalf("Failed to setup schema: %v", err)
	}

	// Now run your repository tests against the real database
	repo := NewPostgresUserRepository(db)

	t.Run("Create and retrieve user", func(t *testing.T) {
		ctx := context.Background()
		user := &User{Username: "integration", Email: "integration@test.com"}

		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("Create() error: %v", err)
		}

		got, err := repo.GetByID(ctx, user.ID)
		if err != nil {
			t.Fatalf("GetByID() error: %v", err)
		}

		if got.Username != user.Username {
			t.Errorf("Username = %v, want %v", got.Username, user.Username)
		}
	})

	t.Run("List all users", func(t *testing.T) {
		ctx := context.Background()
		users, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("List() error: %v", err)
		}

		if len(users) == 0 {
			t.Error("List() returned 0 users")
		}
	})

	t.Run("Delete user", func(t *testing.T) {
		ctx := context.Background()
		user := &User{Username: "todelete", Email: "delete@test.com"}
		repo.Create(ctx, user)

		if err := repo.Delete(ctx, user.ID); err != nil {
			t.Fatalf("Delete() error: %v", err)
		}

		_, err := repo.GetByID(ctx, user.ID)
		if err == nil {
			t.Error("Expected error after delete")
		}
	})
}

// waitForDB polls the database until it accepts connections.
func waitForDB(dsn string, timeoutSeconds int) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(time.Duration(timeoutSeconds) * time.Second)
	for time.Now().Before(deadline) {
		if err := db.Ping(); err == nil {
			return db, nil
		}
		time.Sleep(time.Second)
	}

	db.Close()
	return nil, fmt.Errorf("database not ready after %d seconds", timeoutSeconds)
}

// setupSchema creates the test tables.
func setupSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);`
	_, err := db.Exec(schema)
	return err
}

/*
Why integration tests matter for database code:

1. SQL SYNTAX: Mocks don't catch typos in queries. A real database does.

2. CONSTRAINTS: UNIQUE, FOREIGN KEY, CHECK constraints are enforced at the
   database level. Unit tests with mocks skip these entirely.

3. TRANSACTIONS: Deadlocks, isolation levels, and concurrent access patterns
   can only be tested against a real database.

4. DATA TYPES: timestamp parsing, NULL handling, and type coercion differ
   across databases. Test against the real thing.

5. TESTCONTAINERS: Gives you a fresh, isolated database per test run.
   No state leaks between test suites. Clean teardown guaranteed.

When to use each:
  - Unit tests (with mocks): Business logic, edge cases, error handling
  - Integration tests (real DB): Query correctness, constraints, performance
  - Both: The best codebases have both layers
*/
