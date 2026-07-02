package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

func main() {
	// Connection URI with connection pool settings
	uri := "mongodb://localhost:27017"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Configure client options with connection pool limits
	opts := options.Client().ApplyURI(uri).
		SetMaxPoolSize(50).  // Max connections in the pool
		SetMinPoolSize(5).   // Min idle connections maintained
		SetConnectTimeout(5 * time.Second)

	// Create a new client
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Disconnect when main returns
	defer func() {
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer disconnectCancel()
		if err := client.Disconnect(disconnectCtx); err != nil {
			log.Printf("Error disconnecting: %v", err)
		}
		fmt.Println("Disconnected from MongoDB")
	}()

	// Ping to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}
	fmt.Println("Connected and pinged MongoDB successfully!")

	// List database names to prove connectivity
	databases, err := client.ListDatabaseNames(ctx, bson.M{})
	if err != nil {
		log.Fatalf("Failed to list databases: %v", err)
	}
	fmt.Println("Available databases:", databases)
}
