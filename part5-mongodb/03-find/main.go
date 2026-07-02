package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type User struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Name  string             `bson:"name"`
	Email string             `bson:"email"`
	Age   int                `bson:"age"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, _ := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	defer client.Disconnect(ctx)

	_ = client.Ping(ctx, nil)

	db := client.Database("godb")
	collection := db.Collection("users")

	fmt.Println("=== FindOne with bson.M filter ===")

	// FindOne — retrieve a single document
	var result User
	err := collection.FindOne(ctx, bson.M{"name": "Alice Johnson"}).Decode(&result)
	if err != nil {
		log.Printf("FindOne error: %v", err)
	} else {
		fmt.Printf("Found: %+v\n", result)
	}

	fmt.Println("\n=== Find with cursor — iterate all results ===")

	// Find — returns a cursor over multiple documents
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(ctx)

	// Scan into a slice of structs
	var allUsers []User
	if err := cursor.All(ctx, &allUsers); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d users:\n", len(allUsers))
	for _, u := range allUsers {
		fmt.Printf("  - %s (%s, age %d)\n", u.Name, u.Email, u.Age)
	}

	fmt.Println("\n=== bson.M vs bson.D (ordered filters) ===")

	// bson.M — unordered map (order not guaranteed)
	filter := bson.M{"age": bson.M{"$gte": 25, "$lte": 35}}

	// bson.D — ordered slice (preserves insertion order)
	orderedFilter := bson.D{
		{Key: "age", Value: bson.D{{Key: "$gte", Value: 25}}},
		{Key: "age", Value: bson.D{{Key: "$lte", Value: 35}}},
	}

	cursor, _ = collection.Find(ctx, filter)
	var filtered []User
	_ = cursor.All(ctx, &filtered)
	fmt.Printf("Users aged 25-35 (bson.M): %d found\n", len(filtered))

	cursor, _ = collection.Find(ctx, orderedFilter)
	_ = cursor.All(ctx, &filtered)
	fmt.Printf("Users aged 25-35 (bson.D): %d found\n", len(filtered))

	fmt.Println("\n=== Projection — select specific fields ===")

	// Projection: include name, exclude _id
	opts := options.Find().SetProjection(bson.M{"name": 1, "_id": 0})
	cursor, _ = collection.Find(ctx, bson.M{}, opts)

	// Scan into bson.M to see flexible field selection
	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  Name only: %v\n", doc["name"])
	}

	fmt.Println("\n=== Limit, Sort, Skip ===")

	// Find with Limit, Sort, and Skip
	findOpts := options.Find().
		SetSort(bson.D{{Key: "age", Value: -1}}). // Sort by age descending
		SetLimit(2).                                // Return max 2 documents
		SetSkip(1)                                  // Skip the first result

	cursor, _ = collection.Find(ctx, bson.M{}, findOpts)
	var topUsers []User
	_ = cursor.All(ctx, &topUsers)

	fmt.Println("Top 2 users (sorted by age desc, skip 1):")
	for _, u := range topUsers {
		fmt.Printf("  - %s (age %d)\n", u.Name, u.Age)
	}

	fmt.Println("\n=== cursor.Err() and cursor.Close() ===")

	// Always check for iteration errors
	cursor, _ = collection.Find(ctx, bson.M{})
	for cursor.Next(ctx) {
		var u User
		if err := cursor.Decode(&u); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  Iterated: %s\n", u.Name)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
	}
	cursor.Close(ctx)

	fmt.Println("\n=== Scanning into bson.M (flexible) ===")

	// Decode into bson.M for ad-hoc queries
	var doc bson.M
	err = collection.FindOne(ctx, bson.M{"name": "Bob Smith"}).Decode(&doc)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("Flexible doc: %v\n", doc)
	}
}
