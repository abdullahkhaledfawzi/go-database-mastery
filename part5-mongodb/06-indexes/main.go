package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, _ := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	defer client.Disconnect(ctx)

	_ = client.Ping(ctx, nil)

	db := client.Database("godb")
	collection := db.Collection("users")

	fmt.Println("=== Single field index ===")

	// Single field index on the "email" field
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}}, // 1 = ascending, -1 = descending
		Options: options.Index().SetUnique(true),
	}

	indexName, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created index: %s\n", indexName)

	fmt.Println("\n=== Compound index ===")

	// Compound index on multiple fields
	compoundModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "age", Value: 1},
			{Key: "name", Value: -1},
		},
	}

	indexName, err = collection.Indexes().CreateOne(ctx, compoundModel)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created compound index: %s\n", indexName)

	fmt.Println("\n=== Unique index ===")

	// Ensure uniqueness on a specific field
	uniqueModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "name", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	indexName, err = collection.Indexes().CreateOne(ctx, uniqueModel)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created unique index: %s\n", indexName)

	fmt.Println("\n=== Text index for full-text search ===")

	// Text index for searching within string fields
	textModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "name", Value: "text"},
			{Key: "email", Value: "text"},
		},
	}

	indexName, err = collection.Indexes().CreateOne(ctx, textModel)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created text index: %s\n", indexName)

	// Use text index with $text query
	var results []bson.M
	cursor, err := collection.Find(ctx, bson.M{
		"$text": bson.M{"$search": "Alice"},
	})
	if err == nil {
		_ = cursor.All(ctx, &results)
		fmt.Printf("Text search for 'Alice': %d results\n", len(results))
	}

	fmt.Println("\n=== TTL index (auto-expire documents) ===")

	// TTL index expires documents after a set duration
	// Useful for session tokens, temporary data, etc.
	ttlModel := mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: 1}},
		Options: options.Index().
			SetExpireAfterSeconds(86400), // 24 hours in seconds
	}

	indexName, err = collection.Indexes().CreateOne(ctx, ttlModel)
	if err != nil {
		log.Printf("TTL index note: %v", err)
	} else {
		fmt.Printf("Created TTL index: %s (expires after 86400s)\n", indexName)
	}

	fmt.Println("\n=== List all indexes ===")

	// List all indexes on the collection
	cursor, err = collection.Indexes().List(ctx)
	if err != nil {
		log.Fatal(err)
	}

	var indexes []bson.M
	if err := cursor.All(ctx, &indexes); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Total indexes on 'users': %d\n", len(indexes))
	for _, idx := range indexes {
		fmt.Printf("  - %v\n", idx["name"])
	}

	fmt.Println("\n=== Explain query plan ===")

	// Explain a query to see which index is used
	cmd := bson.M{
		"explain": bson.M{
			"find": "users",
			"filter": bson.M{"name": "Alice Johnson"},
		},
	}

	var explanation bson.M
	err = db.RunCommand(ctx, cmd).Decode(&explanation)
	if err != nil {
		log.Printf("Explain error: %v", err)
	} else {
		fmt.Printf("Query plan: %v\n", explanation["queryPlanner"])
	}
}
