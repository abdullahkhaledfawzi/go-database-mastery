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

	fmt.Println("=== UpdateOne with $set ===")

	// UpdateOne — modify a single document
	result, err := collection.UpdateOne(
		ctx,
		bson.M{"name": "Alice Johnson"},           // filter
		bson.M{"$set": bson.M{"age": 31}},         // update with $set
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Matched: %d, Modified: %d\n", result.MatchedCount, result.ModifiedCount)

	fmt.Println("\n=== UpdateMany ===")

	// UpdateMany — modify multiple documents
	result, err = collection.UpdateMany(
		ctx,
		bson.M{"age": bson.M{"$lt": 30}},          // filter: age < 30
		bson.M{"$set": bson.M{"tags": []string{"junior"}}},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Matched: %d, Modified: %d\n", result.MatchedCount, result.ModifiedCount)

	fmt.Println("\n=== Various update operators ===")

	// $unset — remove a field
	_, _ = collection.UpdateOne(ctx,
		bson.M{"name": "Bob Smith"},
		bson.M{"$unset": bson.M{"tags": ""}},
	)

	// $push — append to an array
	_, _ = collection.UpdateOne(ctx,
		bson.M{"name": "Alice Johnson"},
		bson.M{"$push": bson.M{"tags": "vip"}},
	)

	// $pull — remove from an array
	_, _ = collection.UpdateOne(ctx,
		bson.M{"name": "Alice Johnson"},
		bson.M{"$pull": bson.M{"tags": "junior"}},
	)

	// $inc — increment a numeric field
	result, _ = collection.UpdateOne(ctx,
		bson.M{"name": "Charlie Brown"},
		bson.M{"$inc": bson.M{"age": 5}},
	)
	fmt.Printf("Charlie age incremented: Matched=%d Modified=%d\n",
		result.MatchedCount, result.ModifiedCount)

	// $rename — rename a field
	_, _ = collection.UpdateOne(ctx,
		bson.M{"name": "Diana Prince"},
		bson.M{"$rename": bson.M{"email": "contact_email"}},
	)

	fmt.Println("\n=== Upsert: update or insert ===")

	// Upsert — update if exists, insert if not
	upsertResult, err := collection.UpdateOne(
		ctx,
		bson.M{"name": "Frank Castle"},             // filter
		bson.M{"$set": bson.M{                     // update
			"email": "frank@example.com",
			"age":   40,
		}},
		options.Update().SetUpsert(true),            // enable upsert
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Matched: %d, Modified: %d, UpsertedID: %v\n",
		upsertResult.MatchedCount,
		upsertResult.ModifiedCount,
		upsertResult.UpsertedID,
	)

	fmt.Println("\nAll updates completed!")
}
