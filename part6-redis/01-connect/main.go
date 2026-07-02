package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// --- 1. Basic connection with default options ---
	fmt.Println("=== 1. Basic Connection ===")
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password
		DB:       0,  // default DB
	})

	// Ping to verify connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Ping failed: %v\n", err)
		return
	}
	fmt.Printf("Connected! Ping response: %s\n\n", pong)
	rdb.Close()

	// --- 2. Full Options struct ---
	fmt.Println("=== 2. Full Options Struct ===")
	rdb2 := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		PoolSize:     10,               // max number of socket connections
		MinIdleConns: 3,                // min idle connections to keep
		PoolTimeout:  30 * time.Second, // timeout to get connection from pool
		ReadTimeout:  3 * time.Second,  // timeout for read operations
		WriteTimeout: 3 * time.Second,  // timeout for write operations
		DialTimeout:  5 * time.Second,  // timeout for establishing connection
	})

	pong, err = rdb2.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Ping failed: %v\n", err)
		return
	}
	fmt.Printf("Full options connected! Ping: %s\n\n", pong)
	rdb2.Close()

	// --- 3. Using a URL string ---
	fmt.Println("=== 3. URL Connection ===")
	opt, err := redis.ParseURL("redis://localhost:6379/0")
	if err != nil {
		fmt.Printf("ParseURL failed: %v\n", err)
		return
	}
	rdb3 := redis.NewClient(opt)

	pong, err = rdb3.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Ping failed: %v\n", err)
		return
	}
	fmt.Printf("URL connected! Ping: %s\n", pong)
	rdb3.Close()

	// --- 4. Connection with password and specific DB ---
	fmt.Println("\n=== 4. Password + Specific DB ===")
	rdb4 := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",       // set password here if Redis requires auth
		DB:       2,        // use DB index 2
	})

	pong, err = rdb4.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Ping failed: %v\n", err)
		return
	}
	fmt.Printf("DB2 connected! Ping: %s\n", pong)

	// Quick test in DB 2
	rdb4.Set(ctx, "db2-test", "hello from db2", 10*time.Second)
	val, _ := rdb4.Get(ctx, "db2-test").Result()
	fmt.Printf("DB2 value: %s\n", val)

	rdb4.Del(ctx, "db2-test")
	rdb4.Close()

	fmt.Println("\nAll connection examples completed!")
}
