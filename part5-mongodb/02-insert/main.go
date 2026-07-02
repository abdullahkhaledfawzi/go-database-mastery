package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// User represents a document in the users collection
type User struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Name  string             `bson:"name"`
	Email string             `bson:"email"`
	Age   int                `bson:"age"`
	Tags  []string           `bson:"tags,omitempty"`
}

func main() {
	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	db := client.Database("godb")
	collection := db.Collection("users")

	fmt.Println("=== InsertOne with a struct ===")

	// InsertOne — insert a single document
	user := User{
		Name:  "Alice Johnson",
		Email: "alice@example.com",
		Age:   30,
		Tags:  []string{"admin", "active"},
	}

	result, err := collection.InsertOne(ctx, user)
	if err != nil {
		log.Fatal(err)
	}

	// InsertedID is an ObjectID if no _id was provided
	fmt.Printf("Inserted document with ID: %v\n", result.InsertedID)

	// Use primitive.NewObjectID() for explicit IDs
	// id := primitive.NewObjectID()

	// Use primitive.NewObjectIDFromHex() for string IDs
	// id := primitive.NewObjectIDFromHex("507f1f77bcf86cd799439011")

	fmt.Println("\n=== InsertMany with a slice of structs ===")

	// InsertMany — insert multiple documents at once
	users := []interface{}{
		User{Name: "Bob Smith", Email: "bob@example.com", Age: 25},
		User{Name: "Charlie Brown", Email: "charlie@example.com", Age: 35},
		User{Name: "Diana Prince", Email: "diana@example.com", Age: 28},
		User{Name: "Eve Adams", Email: "eve@example.com", Age: 42},
	}

	manyResult, err := collection.InsertMany(ctx, users)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Inserted %d documents\n", len(manyResult.InsertedIDs))
	for i, id := range manyResult.InsertedIDs {
		fmt.Printf("  Document %d -> ID: %v\n", i+1, id)
	}

	fmt.Println("\n=== Duplicate key error handling ===")

	// Attempt to insert a duplicate _id to demonstrate error handling
	duplicate := User{
		ID:    user.ID, // Reuse the ID from InsertOne above
		Name:  "Duplicate User",
		Email: "dup@example.com",
	}

	_, err = collection.InsertOne(ctx, duplicate)
	if err != nil {
		// MongoDB returns a WriteException for duplicate _id
		fmt.Printf("Expected duplicate key error: %v\n", err)
	}

	fmt.Println("\nAll inserts completed!")
}
