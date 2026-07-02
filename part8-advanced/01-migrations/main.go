package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	action := flag.String("action", "up", "Migration action: up, down, version, steps")
	steps := flag.Int("steps", 1, "Number of steps for 'steps' action")
	flag.Parse()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/mydb?sslmode=disable"
	}

	// file:// source reads SQL files from the filesystem.
	// In production you might use httpfs or embed the files.
	sourceURL := "file://migrations"

	m, err := migrate.New(sourceURL, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	switch *action {
	case "up":
		// Apply all pending migrations.
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration up failed: %v", err)
		}
		fmt.Println("All migrations applied successfully")

	case "down":
		// Rolling back in production is dangerous.
		// Always review what a down migration does before running it.
		fmt.Println("WARNING: Rolling back migrations can cause data loss!")
		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration down failed: %v", err)
		}
		fmt.Println("Migrations rolled back successfully")

	case "version":
		// Check the current migration version.
		// This reads the schema_migrations table.
		version, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		fmt.Printf("Current version: %d (dirty: %v)\n", version, dirty)

	case "steps":
		// Apply or rollback a specific number of migrations.
		if *steps > 0 {
			if err := m.Steps(*steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				log.Fatalf("Migration steps failed: %v", err)
			}
			fmt.Printf("Applied %d migration(s) forward\n", *steps)
		} else {
			if err := m.Steps(*steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				log.Fatalf("Migration steps failed: %v", err)
			}
			fmt.Printf("Rolled back %d migration(s)\n", -*steps)
		}

	default:
		log.Fatalf("Unknown action: %s (valid: up, down, version, steps)", *action)
	}
}

/*
Key concepts demonstrated:

EXPAND / CONTRACT PATTERN:
When adding a new column or table, always do it in two phases:
  1. Expand: Add the new column/table (migration 000003)
  2. Deploy code that writes to the new column
  3. Contract: Remove old column/data in a later migration

This prevents downtime during deployments. Old code keeps working while
new code is deployed, and only then do you remove the old schema.

ADVISORY LOCKS:
golang-migrate acquires a PostgreSQL advisory lock before running migrations.
This prevents two instances from running migrations concurrently, which could
corrupt the schema_migrations table or apply conflicting changes.

In production:
  - Run migrations as a separate job before starting app containers
  - Never run migrations inside your application startup
  - Use lock_timeout to avoid blocking deploys

Example deployment pipeline:
  1. kubectl run db-migrate --image=myapp --command -- migrate -action=up
  2. Wait for it to complete
  3. kubectl rollout restart deployment/myapp
*/
