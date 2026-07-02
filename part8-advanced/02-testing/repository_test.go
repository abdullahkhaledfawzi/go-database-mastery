package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// setupTestDB creates a clean test database connection.
// In real tests you'd use a testcontainer or a dedicated test DB.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := "postgres://postgres:password@localhost:5432/testdb?sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to test DB: %v", err)
	}

	db.SetMaxOpenConns(1)

	// Clean slate for each test
	db.Exec("DELETE FROM users")

	return db
}

// TestCreateUser demonstrates table-driven tests for the Create method.
func TestCreateUser(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresUserRepository(db)

	tests := []struct {
		name    string
		user    *User
		wantErr bool
	}{
		{
			name:    "valid user",
			user:    &User{Username: "alice", Email: "alice@example.com"},
			wantErr: false,
		},
		{
			name:    "duplicate username",
			user:    &User{Username: "alice", Email: "alice2@example.com"},
			wantErr: true,
		},
		{
			name:    "empty username",
			user:    &User{Username: "", Email: "empty@example.com"},
			wantErr: true,
		},
		{
			name:    "duplicate email",
			user:    &User{Username: "bob", Email: "alice@example.com"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err := repo.Create(ctx, tt.user)

			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.user.ID == 0 {
				t.Error("Create() did not set user ID")
			}

			if !tt.wantErr && tt.user.CreatedAt.IsZero() {
				t.Error("Create() did not set CreatedAt")
			}
		})
	}
}

// TestGetByID tests retrieving a single user.
func TestGetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresUserRepository(db)

	ctx := context.Background()

	// Insert a user to retrieve
	user := &User{Username: "gettest", Email: "get@example.com"}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("Setup create failed: %v", err)
	}

	tests := []struct {
		name    string
		id      int
		wantErr bool
		wantNil bool
	}{
		{"existing user", user.ID, false, false},
		{"non-existent user", 999999, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByID(ctx, tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantNil && got != nil {
				t.Errorf("GetByID() expected nil, got %v", got)
			}

			if !tt.wantNil && got != nil && got.Username != user.Username {
				t.Errorf("GetByID() username = %v, want %v", got.Username, user.Username)
			}
		})
	}
}

// TestList tests the List method.
func TestList(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresUserRepository(db)

	ctx := context.Background()

	// Seed some users
	for i := 0; i < 3; i++ {
		u := &User{Username: "listuser" + string(rune('a'+i)), Email: "list" + string(rune('a'+i)) + "@example.com"}
		repo.Create(ctx, u)
	}

	users, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(users) < 3 {
		t.Errorf("List() returned %d users, want >= 3", len(users))
	}
}

// TestDelete tests removing a user.
func TestDelete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewPostgresUserRepository(db)

	ctx := context.Background()

	user := &User{Username: "deleteme", Email: "delete@example.com"}
	repo.Create(ctx, user)

	// Delete existing user
	if err := repo.Delete(ctx, user.ID); err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	// Verify it's gone
	_, err := repo.GetByID(ctx, user.ID)
	if err == nil {
		t.Error("GetByID() after delete should return error")
	}

	// Delete non-existent user
	if err := repo.Delete(ctx, 999999); err == nil {
		t.Error("Delete() non-existent should return error")
	}
}
