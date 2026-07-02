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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("Warning: cannot connect to MongoDB: %v", err)
		return
	}

	db := client.Database("godb")
	collection := db.Collection("events")

	// Watch the entire database for changes (all collections)
	fmt.Println("=== Database-level change stream ===")

	dbStream, err := db.Watch(ctx, mongo.Pipeline{})
	if err != nil {
		log.Printf("Database watch error: %v", err)
	} else {
		defer dbStream.Close(ctx)
		fmt.Println("Database change stream opened")
	}

	// Watch a specific collection
	fmt.Println("\n=== Collection-level change stream ===")

	// Pipeline to filter only specific event types
	filterPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"operationType": bson.M{"$in": []string{"insert", "update", "replace"}},
		}}},
	}

	stream, err := collection.Watch(ctx, filterPipeline)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close(ctx)

	fmt.Println("Change stream is listening on 'events' collection...")
	fmt.Println("(Waiting 5 seconds for test events...)")

	// Spawn a goroutine that inserts test events
	go func() {
		time.Sleep(1 * time.Second)

		// Insert events to trigger change stream
		collection.InsertOne(ctx, bson.M{"type": "login", "user": "alice", "ts": time.Now()})
		time.Sleep(500 * time.Millisecond)
		collection.InsertOne(ctx, bson.M{"type": "purchase", "user": "bob", "amount": 99.99})
		time.Sleep(500 * time.Millisecond)
		collection.UpdateOne(ctx,
			bson.M{"type": "login"},
			bson.M{"$set": bson.M{"status": "active"}},
		)
		time.Sleep(500 * time.Millisecond)
		collection.InsertOne(ctx, bson.M{"type": "logout", "user": "alice"})
	}()

	// Read change events from the stream
	for i := 0; i < 4; i++ {
		if !stream.Next(ctx) {
			break
		}

		var event bson.M
		if err := stream.Decode(&event); err != nil {
			log.Printf("Decode error: %v", err)
			continue
		}

		// Inspect event fields
		opType := event["operationType"]
		ns := event["ns"].(bson.M)
		docKey := event["docKey"].(bson.M)

		fmt.Printf("Event #%d:\n", i+1)
		fmt.Printf("  Operation: %v\n", opType)
		fmt.Printf("  Collection: %v.%v\n", ns["db"], ns["coll"])
		fmt.Printf("  Document ID: %v\n", docKey["_id"])

		// FullDocument contains the current state of the document
		// (only available if UpdateDescription is configured)
		if fullDoc, ok := event["fullDocument"]; ok {
			fmt.Printf("  Full Document: %v\n", fullDoc)
		}

		// UpdateDescription shows what changed
		if updateDesc, ok := event["updateDescription"]; ok {
			fmt.Printf("  Updated fields: %v\n", updateDesc)
		}

		fmt.Println()
	}

	fmt.Println("=== Resume token handling ===")

	// Save the resume token so you can resume from where you left off
	resumeToken := stream.ResumeToken()
	if resumeToken != nil {
		fmt.Printf("Resume token saved: %v\n", resumeToken)

		// Resume from the saved token later
		resumeOpts := options.ChangeStream().
			SetResumeAfter(resumeToken)

		resumedStream, err := collection.Watch(ctx, mongo.Pipeline{}, resumeOpts)
		if err != nil {
			log.Printf("Resume error: %v", err)
		} else {
			defer resumedStream.Close(ctx)
			fmt.Println("Resumed stream from last token — listening for new events...")
		}
	}

	fmt.Println("\n=== Event types reference ===")

	fmt.Println("Available operation types:")
	fmt.Println("  insert     — new document created")
	fmt.Println("  update     — existing document modified")
	fmt.Println("  replace    — document fully replaced")
	fmt.Println("  delete     — document removed")
	fmt.Println("  drop       — collection dropped")
	fmt.Println("  invalidate — collection invalidated (renamed/dropped)")

	fmt.Println("\nChange stream demo completed!")
}
