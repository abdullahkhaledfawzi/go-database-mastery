package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresUserRepository implements UserRepository using pgx connection pool.
type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository creates a new PostgreSQL repository.
func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

// Create inserts a new user into PostgreSQL.
func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (username, email)
		VALUES ($1, $2)
		RETURNING id`

	return r.pool.QueryRow(ctx, query, user.Username, user.Email).Scan(&user.ID)
}

// GetByID retrieves a user by primary key.
func (r *PostgresUserRepository) GetByID(ctx context.Context, id int) (*User, error) {
	query := `
		SELECT id, username, email
		FROM users
		WHERE id = $1`

	user := &User{}
	err := r.pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Username, &user.Email)

	if err != nil {
		return nil, fmt.Errorf("get user %d: %w", id, err)
	}

	return user, nil
}

// GetByEmail retrieves a user by email address.
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, username, email
		FROM users
		WHERE email = $1`

	user := &User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Username, &user.Email)

	if err != nil {
		return nil, fmt.Errorf("get user by email %s: %w", email, err)
	}

	return user, nil
}

// Update modifies an existing user record.
func (r *PostgresUserRepository) Update(ctx context.Context, user *User) error {
	query := `
		UPDATE users
		SET username = $1, email = $2, updated_at = NOW()
		WHERE id = $3`

	_, err := r.pool.Exec(ctx, query, user.Username, user.Email, user.ID)
	if err != nil {
		return fmt.Errorf("update user %d: %w", user.ID, err)
	}

	return nil
}

// Delete removes a user by ID.
func (r *PostgresUserRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete user %d: %w", id, err)
	}

	return nil
}

// List retrieves users with pagination.
func (r *PostgresUserRepository) List(ctx context.Context, offset, limit int) ([]User, error) {
	query := `
		SELECT id, username, email
		FROM users
		ORDER BY id
		OFFSET $1 LIMIT $2`

	rows, err := r.pool.Query(ctx, query, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

/*
The PostgreSQL implementation uses pgxpool for connection pooling.
pgx is the recommended PostgreSQL driver for Go in 2024+.

Key advantages over database/sql:
  - Better performance (no encoding/decoding overhead)
  - Native PostgreSQL types (JSON, arrays, hstore)
  - Connection pool built-in (pgxpool)
  - Better error handling
*/
