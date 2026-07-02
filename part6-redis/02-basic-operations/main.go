package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()

	// Ping
	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis not available: %v\n", err)
		return
	}

	// Clean up before starting
	rdb.Del(ctx, "name", "age", "counter", "nx-key", "k1", "k2", "k3")

	// --- 1. SET with expiration ---
	fmt.Println("=== 1. SET & GET ===")
	err := rdb.Set(ctx, "name", "Alice", 30*time.Second).Err()
	if err != nil {
		fmt.Printf("Set failed: %v\n", err)
		return
	}

	val, err := rdb.Get(ctx, "name").Result()
	if err != nil {
		fmt.Printf("Get failed: %v\n", err)
		return
	}
	fmt.Printf("name = %s\n", val)

	// Set without expiration (persists forever)
	rdb.Set(ctx, "age", "30", 0)
	fmt.Printf("age = %s\n", rdb.Get(ctx, "age").Val())

	// --- 2. DEL (delete keys) ---
	fmt.Println("\n=== 2. DEL ===")
	deleted, err := rdb.Del(ctx, "name", "age").Result()
	if err != nil {
		fmt.Printf("Del failed: %v\n", err)
		return
	}
	fmt.Printf("Deleted %d key(s)\n", deleted)
	fmt.Printf("name after delete: %q (error: %v)\n", rdb.Get(ctx, "name").Val(), rdb.Get(ctx, "name").Err())

	// --- 3. EXISTS ---
	fmt.Println("\n=== 3. EXISTS ===")
	rdb.Set(ctx, "name", "Bob", 0)
	exists, err := rdb.Exists(ctx, "name").Result()
	fmt.Printf("name exists: %d (1=yes, 0=no)\n", exists)
	exists, _ = rdb.Exists(ctx, "nonexistent").Result()
	fmt.Printf("nonexistent exists: %d\n", exists)

	// --- 4. EXPIRE / TTL / PERSIST ---
	fmt.Println("\n=== 4. EXPIRE / TTL / PERSIST ===")
	rdb.Set(ctx, "temp", "data", 0)
	rdb.Expire(ctx, "temp", 60*time.Second)
	ttl, _ := rdb.TTL(ctx, "temp").Result()
	fmt.Printf("temp TTL after Expire: %v\n", ttl)

	// Check TTL
	ttl, _ = rdb.TTL(ctx, "temp").Result()
	fmt.Printf("temp TTL: %v\n", ttl)

	// Persist removes the expiration
	rdb.Persist(ctx, "temp")
	ttl, _ = rdb.TTL(ctx, "temp").Result()
	fmt.Printf("temp TTL after Persist: %v (should be -1)\n", ttl)

	// --- 5. INCR / DECR ---
	fmt.Println("\n=== 5. INCR / DECR ===")
	rdb.Set(ctx, "counter", "10", 0)

	incrVal, _ := rdb.Incr(ctx, "counter").Result()
	fmt.Printf("counter after Incr: %d\n", incrVal)

	incrbyVal, _ := rdb.IncrBy(ctx, "counter", 5).Result()
	fmt.Printf("counter after IncrBy(5): %d\n", incrbyVal)

	decrVal, _ := rdb.Decr(ctx, "counter").Result()
	fmt.Printf("counter after Decr: %d\n", decrVal)

	decrbyVal, _ := rdb.DecrBy(ctx, "counter", 3).Result()
	fmt.Printf("counter after DecrBy(3): %d\n", decrbyVal)

	// --- 6. SetNX (Set if Not Exists) ---
	fmt.Println("\n=== 6. SetNX ===")
	ok, _ := rdb.SetNX(ctx, "nx-key", "first", 0).Result()
	fmt.Printf("SetNX 'nx-key' (first attempt): %v\n", ok)

	ok, _ = rdb.SetNX(ctx, "nx-key", "second", 0).Result()
	fmt.Printf("SetNX 'nx-key' (second attempt): %v\n", ok)
	fmt.Printf("nx-key value: %s\n", rdb.Get(ctx, "nx-key").Val())

	// --- 7. MSet / MGet (multiple) ---
	fmt.Println("\n=== 7. MSet / MGet ===")
	rdb.MSet(ctx, "k1", "v1", "k2", "v2", "k3", "v3")
	vals, err := rdb.MGet(ctx, "k1", "k2", "k3").Result()
	if err != nil {
		fmt.Printf("MGet failed: %v\n", err)
		return
	}
	fmt.Printf("MGet result: %v\n", vals)

	// --- 8. Appending to a string ---
	fmt.Println("\n=== 8. APPEND ===")
	rdb.Set(ctx, "greeting", "Hello", 0)
	rdb.Append(ctx, "greeting", " World")
	fmt.Printf("greeting after Append: %s\n", rdb.Get(ctx, "greeting").Val())

	// --- Cleanup ---
	rdb.Del(ctx, "name", "temp", "counter", "nx-key", "k1", "k2", "k3", "greeting")
	fmt.Println("\nAll basic operations completed!")
}
