package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// User represents a user stored in the "database"
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// FakeDB simulates a slow database
type FakeDB struct {
	users map[int]*User
}

func NewFakeDB() *FakeDB {
	return &FakeDB{
		users: map[int]*User{
			1: {ID: 1, Name: "Alice", Email: "alice@example.com", Age: 30},
			2: {ID: 2, Name: "Bob", Email: "bob@example.com", Age: 25},
			3: {ID: 3, Name: "Charlie", Email: "charlie@example.com", Age: 35},
		},
	}
}

func (db *FakeDB) GetUser(id int) (*User, error) {
	// Simulate slow DB query
	time.Sleep(100 * time.Millisecond)
	user, ok := db.users[id]
	if !ok {
		return nil, fmt.Errorf("user %d not found", id)
	}
	return user, nil
}

func (db *FakeDB) UpdateUser(id int, name string) error {
	time.Sleep(50 * time.Millisecond)
	if user, ok := db.users[id]; ok {
		user.Name = name
		return nil
	}
	return fmt.Errorf("user %d not found", id)
}

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis not available: %v\n", err)
		return
	}

	db := NewFakeDB()

	// Clean up
	rdb.Del(ctx, "cache:user:1", "cache:user:2", "cache:user:3", "lock:user:1")

	// ========================================
	// 1. Cache-Aside (Lazy Loading)
	// ========================================
	fmt.Println("========================================")
	fmt.Println("1. CACHE-ASIDE (LAZY LOADING)")
	fmt.Println("========================================")
	fmt.Println("Flow: Check cache → miss → query DB → store in cache\n")

	// First call — cache miss
	user, cacheHit := getCachedUser(ctx, rdb, db, 1)
	fmt.Printf("User 1: %+v (cache hit: %v)\n", user, cacheHit)

	// Second call — cache hit
	user, cacheHit = getCachedUser(ctx, rdb, db, 1)
	fmt.Printf("User 1: %+v (cache hit: %v)\n", user, cacheHit)

	// ========================================
	// 2. Cache Invalidation
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("2. CACHE INVALIDATION")
	fmt.Println("========================================")
	fmt.Println("Delete cache when DB data changes.\n")

	// Read user (populates cache)
	user, _ = getCachedUser(ctx, rdb, db, 2)
	fmt.Printf("Before update: %+v\n", user)

	// Update in DB and invalidate cache
	db.UpdateUser(2, "Bobby")
	invalidateUserCache(ctx, rdb, 2)
	fmt.Println("Cache invalidated for user 2")

	// Read again — fetches fresh from DB
	user, cacheHit = getCachedUser(ctx, rdb, db, 2)
	fmt.Printf("After update: %+v (cache hit: %v)\n", user, cacheHit)

	// ========================================
	// 3. TTL-Based Expiration
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("3. TTL-BASED EXPIRATION")
	fmt.Println("========================================")

	rdb.Del(ctx, "cache:user:3")
	setUserCache(ctx, rdb, 3, &User{ID: 3, Name: "Charlie", Email: "charlie@example.com", Age: 35}, 5*time.Second)

	ttl, _ := rdb.TTL(ctx, "cache:user:3").Result()
	fmt.Printf("User 3 cache TTL: %v\n", ttl)

	// ========================================
	// 4. Write-Through (write to both)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("4. WRITE-THROUGH")
	fmt.Println("========================================")
	fmt.Println("Write to both cache and DB simultaneously.\n")

	newUser := &User{ID: 4, Name: "Diana", Email: "diana@example.com", Age: 28}
	writeThroughUser(ctx, rdb, db, newUser)

	// Verify it's in cache
	user, cacheHit = getCachedUser(ctx, rdb, db, 4)
	fmt.Printf("User 4: %+v (cache hit: %v)\n", user, cacheHit)

	// ========================================
	// 5. Cache Stampede Protection
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("5. CACHE STAMPEDE PROTECTION")
	fmt.Println("========================================")
	fmt.Println("Prevent multiple goroutines from all hitting DB on cache miss.\n")

	rdb.Del(ctx, "cache:user:1", "lock:user:1")

	var wg sync.WaitGroup
	results := make(chan *User, 10)

	// Simulate 5 concurrent requests for the same key
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			user, err := getCachedUserWithLock(ctx, rdb, db, 1)
			if err != nil {
				fmt.Printf("  Goroutine %d: error: %v\n", goroutineID, err)
				return
			}
			results <- user
		}(i)
	}

	// Wait and collect
	go func() {
		wg.Wait()
		close(results)
	}()

	for user := range results {
		fmt.Printf("  Got user: %s\n", user.Name)
	}

	// Cleanup
	rdb.Del(ctx, "cache:user:1", "cache:user:2", "cache:user:3", "cache:user:4", "lock:user:1")

	fmt.Println("\nAll caching pattern examples completed!")
}

// ========================================
// Cache-Aside Functions
// ========================================

func getCachedUser(ctx context.Context, rdb *redis.Client, db *FakeDB, id int) (*User, bool) {
	key := fmt.Sprintf("cache:user:%d", id)

	// 1. Try cache first
	data, err := rdb.Get(ctx, key).Bytes()
	if err == nil {
		var user User
		json.Unmarshal(data, &user)
		return &user, true
	}

	// 2. Cache miss — query DB
	user, err := db.GetUser(id)
	if err != nil {
		fmt.Printf("  DB error: %v\n", err)
		return nil, false
	}

	// 3. Store in cache
	setUserCache(ctx, rdb, id, user, 30*time.Second)
	return user, false
}

func setUserCache(ctx context.Context, rdb *redis.Client, id int, user *User, ttl time.Duration) {
	key := fmt.Sprintf("cache:user:%d", id)
	data, _ := json.Marshal(user)
	rdb.Set(ctx, key, data, ttl)
}

func invalidateUserCache(ctx context.Context, rdb *redis.Client, id int) {
	key := fmt.Sprintf("cache:user:%d", id)
	rdb.Del(ctx, key)
}

// ========================================
// Write-Through
// ========================================

func writeThroughUser(ctx context.Context, rdb *redis.Client, db *FakeDB, user *User) {
	// Write to DB
	db.users[user.ID] = user

	// Write to cache
	setUserCache(ctx, rdb, user.ID, user, 30*time.Second)
	fmt.Printf("  Written to DB and cache: %+v\n", user)
}

// ========================================
// Cache Stampede Protection with SetNX
// ========================================

func getCachedUserWithLock(ctx context.Context, rdb *redis.Client, db *FakeDB, id int) (*User, error) {
	key := fmt.Sprintf("cache:user:%d", id)
	lockKey := fmt.Sprintf("lock:user:%d", id)

	// 1. Try cache
	data, err := rdb.Get(ctx, key).Bytes()
	if err == nil {
		var user User
		json.Unmarshal(data, &user)
		fmt.Printf("  Cache hit for user %d\n", id)
		return &user, nil
	}

	// 2. Try to acquire lock (SetNX with short TTL)
	acquired, _ := rdb.SetNX(ctx, lockKey, "1", 5*time.Second).Result()
	if !acquired {
		// Another goroutine is fetching — wait and retry cache
		time.Sleep(200 * time.Millisecond)
		data, err := rdb.Get(ctx, key).Bytes()
		if err == nil {
			var user User
			json.Unmarshal(data, &user)
			fmt.Printf("  Got user %d after waiting for lock\n", id)
			return &user, nil
		}
		return nil, fmt.Errorf("could not fetch user %d", id)
	}

	// 3. We acquired the lock — fetch from DB
	fmt.Printf("  Cache miss + acquired lock for user %d, querying DB\n", id)
	user, err := db.GetUser(id)
	if err != nil {
		rdb.Del(ctx, lockKey)
		return nil, err
	}

	// 4. Store in cache and release lock
	setUserCache(ctx, rdb, id, user, 30*time.Second)
	rdb.Del(ctx, lockKey)

	return user, nil
}

// Helper for random sleep (unused but available for testing)
func randomSleep(min, max time.Duration) {
	time.Sleep(min + time.Duration(rand.Int63n(int64(max-min))))
}
