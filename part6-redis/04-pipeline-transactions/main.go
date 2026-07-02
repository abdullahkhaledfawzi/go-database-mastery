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

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis not available: %v\n", err)
		return
	}

	// Clean up
	rdb.Del(ctx, "pipeline:k1", "pipeline:k2", "pipeline:k3",
		"tx:counter", "tx:name", "tx:batch:a", "tx:batch:b", "tx:batch:c")

	// ========================================
	// 1. PIPELINE — batch commands, single round trip
	// ========================================
	fmt.Println("========================================")
	fmt.Println("PIPELINE (Non-atomic batch)")
	fmt.Println("========================================")
	fmt.Println("Pipeline batches multiple commands into a single network round trip.")
	fmt.Println("Commands are NOT guaranteed to execute atomically.\n")

	start := time.Now()

	pipe := rdb.Pipeline()
	setCmd1 := pipe.Set(ctx, "pipeline:k1", "val1", 0)
	setCmd2 := pipe.Set(ctx, "pipeline:k2", "val2", 0)
	setCmd3 := pipe.Set(ctx, "pipeline:k3", "val3", 0)
	getCmd := pipe.Get(ctx, "pipeline:k1")

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		fmt.Printf("Pipeline exec error: %v\n", err)
	}

	fmt.Printf("Pipeline executed %d commands in %v\n", len(cmds), time.Since(start))

	// Check individual results
	if setCmd1.Err() != nil {
		fmt.Printf("  Set k1 error: %v\n", setCmd1.Err())
	} else {
		fmt.Printf("  Set k1 = OK\n")
	}
	if setCmd2.Err() != nil {
		fmt.Printf("  Set k2 error: %v\n", setCmd2.Err())
	}
	if setCmd3.Err() != nil {
		fmt.Printf("  Set k3 error: %v\n", setCmd3.Err())
	}
	fmt.Printf("  Get k1 = %s\n", getCmd.Val())

	// ========================================
	// 2. TxPipeline — atomic batch (MULTI/EXEC)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("TxPipeline (Atomic — MULTI/EXEC)")
	fmt.Println("========================================")
	fmt.Println("TxPipeline wraps commands in MULTI/EXEC for atomicity.\n")

	// Set initial value
	rdb.Set(ctx, "tx:counter", "0", 0)
	rdb.Set(ctx, "tx:name", "Alice", 0)

	pipe2 := rdb.TxPipeline()
	incrCmd := pipe2.Incr(ctx, "tx:counter")
	pipe2.Set(ctx, "tx:name", "Bob", 0)
	getCounter := pipe2.Get(ctx, "tx:counter")
	getName := pipe2.Get(ctx, "tx:name")

	cmds2, err := pipe2.Exec(ctx)
	if err != nil {
		fmt.Printf("TxPipeline exec error: %v\n", err)
	}

	fmt.Printf("TxPipeline executed %d commands atomically\n", len(cmds2))
	fmt.Printf("  Counter after Incr: %d\n", incrCmd.Val())
	fmt.Printf("  Name after Set: %s\n", getName.Val())

	// ========================================
	// 3. Transaction with Watch (optimistic locking)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("WATCH + TxPipeline (Optimistic Locking)")
	fmt.Println("========================================")
	fmt.Println("WATCH monitors keys for changes. If a watched key changes")
	fmt.Println("before EXEC, the transaction fails (CAS pattern).\n")

	rdb.Set(ctx, "tx:batch:a", "0", 0)
	rdb.Set(ctx, "tx:batch:b", "0", 0)
	rdb.Set(ctx, "tx:batch:c", "0", 0)

	err = rdb.Watch(ctx, func(tx *redis.Tx) error {
		// Read current values inside the transaction
		val, _ := tx.Get(ctx, "tx:batch:a").Result()
		fmt.Printf("  Inside Watch — current a = %s\n", val)

		// Define what happens at EXEC
		_, err := tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Incr(ctx, "tx:batch:a")
			pipe.Incr(ctx, "tx:batch:b")
			pipe.Incr(ctx, "tx:batch:c")
			return nil
		})
		return err
	}, "tx:batch:a", "tx:batch:b", "tx:batch:c")

	if err != nil {
		fmt.Printf("  Watch transaction failed: %v\n", err)
	} else {
		fmt.Printf("  After Watch: a=%s, b=%s, c=%s\n",
			rdb.Get(ctx, "tx:batch:a").Val(),
			rdb.Get(ctx, "tx:batch:b").Val(),
			rdb.Get(ctx, "tx:batch:c").Val(),
		)
	}

	// ========================================
	// 4. Performance Comparison
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("PERFORMANCE COMPARISON")
	fmt.Println("========================================")

	rdb.Del(ctx, "perf:key")

	// Individual commands
	start = time.Now()
	for i := 0; i < 100; i++ {
		rdb.Set(ctx, fmt.Sprintf("perf:key%d", i), "val", 0)
	}
	individualTime := time.Since(start)
	rdb.Del(ctx, "perf:key0", "perf:key1", "perf:key2", "perf:key3", "perf:key4")

	// Pipeline
	start = time.Now()
	pipe = rdb.Pipeline()
	for i := 0; i < 100; i++ {
		pipe.Set(ctx, fmt.Sprintf("perf:key%d", i), "val", 0)
	}
	pipe.Exec(ctx)
	pipelineTime := time.Since(start)

	// Cleanup
	pipe = rdb.Pipeline()
	for i := 0; i < 100; i++ {
		pipe.Del(ctx, fmt.Sprintf("perf:key%d", i))
	}
	pipe.Exec(ctx)

	fmt.Printf("100 individual SETs: %v\n", individualTime)
	fmt.Printf("100 pipelined SETs:  %v\n", pipelineTime)
	if pipelineTime > 0 {
		speedup := float64(individualTime) / float64(pipelineTime)
		fmt.Printf("Pipeline is %.1fx faster\n", speedup)
	}

	// Cleanup
	rdb.Del(ctx, "pipeline:k1", "pipeline:k2", "pipeline:k3",
		"tx:counter", "tx:name", "tx:batch:a", "tx:batch:b", "tx:batch:c")

	fmt.Println("\nPipeline & transaction examples completed!")
}
