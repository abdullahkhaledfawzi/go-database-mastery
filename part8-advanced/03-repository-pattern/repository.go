package main

import "context"

// User is the domain model shared across all implementations.
// Business logic works with this struct regardless of the database backend.
type User struct {
	ID       int
	Username string
	Email    string
}

// UserRepository defines the contract that any database backend must fulfill.
// This is the key to the repository pattern: your business code depends on
// this interface, not on PostgreSQL or MongoDB directly.
//
// Swapping databases means writing a new implementation, not rewriting business logic.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, offset, limit int) ([]User, error)
}
