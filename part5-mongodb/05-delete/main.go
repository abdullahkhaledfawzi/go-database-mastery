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

	fmt.Println("=== DeleteOne ===")

	// DeleteOne — remove a single document matching the filter
	result, err := collection.DeleteOne(ctx, bson.M{"name": "Eve Adams"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Deleted %d document(s)\n", result.DeletedCount)

	fmt.Println("\n=== DeleteMany ===")

	// DeleteMany — remove all documents matching the filter
	result, err = collection.DeleteMany(ctx, bson.M{"age": bson.M{"$gte": 40}})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Deleted %d document(s)\n", result.DeletedCount)

	fmt.Println("\n=== Delete with complex filter ===")

	// Delete documents using multiple conditions
	result, err = collection.DeleteMany(ctx, bson.M{
		"tags": bson.M{"$in": []string{"inactive", "archived"}},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Deleted %d document(s) with inactive/archived tags\n", result.DeletedCount)

	fmt.Println("\n=== Verify remaining documents ===")

	// Count remaining documents to verify deletes
	count, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Documents remaining in collection: %d\n", count)

	fmt.Println("\nAll deletes completed!")
}
