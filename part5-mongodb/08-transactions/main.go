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

// NOTE: Transactions require a MongoDB replica set (RS).
// For local development, start mongod with: mongod --replSet rs0
// Then initialize with: mongosh --eval "rs.initiate()"

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Connect to the replica set
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		log.Printf("Warning: cannot ping MongoDB (ensure replica set is running): %v", err)
		log.Println("To set up a local replica set:")
		log.Println("  1. Start mongod with --replSet rs0")
		log.Println("  2. Run: mongosh --eval \"rs.initiate()\"")
		log.Println("Skipping transaction demo.")
		return
	}

	db := client.Database("godb")
	collection := db.Collection("accounts")

	// Seed two accounts
	collection.InsertOne(ctx, bson.M{"_id": "alice", "balance": 1000.0})
	collection.InsertOne(ctx, bson.M{"_id": "bob", "balance": 500.0})

	fmt.Println("=== Starting session ===")

	// Start a session
	session, err := client.StartSession()
	if err != nil {
		log.Fatal(err)
	}
	defer session.EndSession(ctx)

	fmt.Println("=== session.WithTransaction — atomic transfer ===")

	// WithTransaction handles start/commit/abort and retries
	// transient transaction errors automatically
	result, err := session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		// Read current balances
		var alice, bob bson.M
		if err := collection.FindOne(sessCtx, bson.M{"_id": "alice"}).Decode(&alice); err != nil {
			return nil, err
		}
		if err := collection.FindOne(sessCtx, bson.M{"_id": "bob"}).Decode(&bob); err != nil {
			return nil, err
		}

		aliceBalance := alice["balance"].(float64)
		_ = bob["balance"].(float64)
		transferAmount := 200.0

		// Validate sufficient balance
		if aliceBalance < transferAmount {
			return nil, fmt.Errorf("insufficient balance: alice has %.2f, need %.2f",
				aliceBalance, transferAmount)
		}

		// Debit Alice
		_, err := collection.UpdateOne(sessCtx,
			bson.M{"_id": "alice"},
			bson.M{"$inc": bson.M{"balance": -transferAmount}},
		)
		if err != nil {
			return nil, err
		}

		// Credit Bob
		_, err = collection.UpdateOne(sessCtx,
			bson.M{"_id": "bob"},
			bson.M{"$inc": bson.M{"balance": transferAmount}},
		)
		if err != nil {
			return nil, err
		}

		fmt.Printf("  Transferred $%.2f from alice to bob\n", transferAmount)
		return "transfer complete", nil
	})

	if err != nil {
		log.Printf("Transaction failed: %v", err)
	} else {
		fmt.Printf("Transaction result: %v\n", result)
	}

	// Verify final balances
	fmt.Println("\n=== Verifying final balances ===")
	var alice, bob bson.M
	_ = collection.FindOne(ctx, bson.M{"_id": "alice"}).Decode(&alice)
	_ = collection.FindOne(ctx, bson.M{"_id": "bob"}).Decode(&bob)

	fmt.Printf("Alice balance: %v\n", alice["balance"])
	fmt.Printf("Bob balance:   %v\n", bob["balance"])

	fmt.Println("\n=== Transaction with insufficient balance (should fail) ===")

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		var account bson.M
		if err := collection.FindOne(sessCtx, bson.M{"_id": "alice"}).Decode(&account); err != nil {
			return nil, err
		}

		if account["balance"].(float64) < 9999.0 {
			return nil, fmt.Errorf("insufficient funds: alice has %.2f, tried to send 9999",
				account["balance"].(float64))
		}

		_, err := collection.UpdateOne(sessCtx,
			bson.M{"_id": "alice"},
			bson.M{"$inc": bson.M{"balance": -9999.0}},
		)
		return nil, err
	})

	if err != nil {
		fmt.Printf("Transaction correctly failed: %v\n", err)
	}
}
