package main

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoUser implements the User model with a BSON-friendly ID field.
// MongoDB uses ObjectID, but for this example we use a simple int counter.
type MongoUser struct {
	ID       int    `bson:"_id"`
	Username string `bson:"username"`
	Email    string `bson:"email"`
}

// MongoUserRepository implements UserRepository using MongoDB.
type MongoUserRepository struct {
	collection *mongo.Collection
}

// NewMongoUserRepository creates a new MongoDB repository.
func NewMongoUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{
		collection: db.Collection("users"),
	}
}

// Create inserts a new user into MongoDB.
func (r *MongoUserRepository) Create(ctx context.Context, user *User) error {
	// In a real app, use a sequence collection or auto-increment pattern
	count, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("count documents: %w", err)
	}

	doc := MongoUser{
		ID:       int(count) + 1,
		Username: user.Username,
		Email:    user.Email,
	}

	_, err = r.collection.InsertOne(ctx, doc)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	user.ID = doc.ID
	return nil
}

// GetByID retrieves a user by ID from MongoDB.
func (r *MongoUserRepository) GetByID(ctx context.Context, id int) (*User, error) {
	var doc MongoUser
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if err != nil {
		return nil, fmt.Errorf("find user %d: %w", id, err)
	}

	return &User{
		ID:       doc.ID,
		Username: doc.Username,
		Email:    doc.Email,
	}, nil
}

// GetByEmail retrieves a user by email from MongoDB.
func (r *MongoUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var doc MongoUser
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if err != nil {
		return nil, fmt.Errorf("find user by email %s: %w", email, err)
	}

	return &User{
		ID:       doc.ID,
		Username: doc.Username,
		Email:    doc.Email,
	}, nil
}

// Update modifies an existing user document.
func (r *MongoUserRepository) Update(ctx context.Context, user *User) error {
	filter := bson.M{"_id": user.ID}
	update := bson.M{
		"$set": bson.M{
			"username": user.Username,
			"email":    user.Email,
		},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("update user %d: %w", user.ID, err)
	}

	return nil
}

// Delete removes a user document by ID.
func (r *MongoUserRepository) Delete(ctx context.Context, id int) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("delete user %d: %w", id, err)
	}

	return nil
}

// List retrieves users with pagination using skip and limit.
func (r *MongoUserRepository) List(ctx context.Context, offset, limit int) ([]User, error) {
	opts := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer cursor.Close(ctx)

	var docs []MongoUser
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("decode users: %w", err)
	}

	users := make([]User, len(docs))
	for i, doc := range docs {
		users[i] = User{
			ID:       doc.ID,
			Username: doc.Username,
			Email:    doc.Email,
		}
	}

	return users, nil
}

/*
Same interface, different backend. This is the power of the repository pattern:

1. Write business logic once against the UserRepository interface
2. Inject PostgresUserRepository for your production PostgreSQL database
3. Inject MongoUserRepository if you switch to MongoDB
4. Inject a mock implementation for unit tests

Dependency injection in main:
    dbPool, _ := pgxpool.New(ctx, connString)
    repo := NewPostgresUserRepository(dbPool)

    // OR swap to MongoDB:
    // client, _ := mongo.Connect(ctx, options.Client().ApplyURI(uri))
    // repo := NewMongoUserRepository(client.Database("myapp"))

    app := NewApp(repo)
    app.Run()

The app doesn't know or care which database it's talking to.
*/
