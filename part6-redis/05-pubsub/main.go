package main

import (
	"context"
	"fmt"
	"sync"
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

	// ========================================
	// 1. Basic Pub/Sub
	// ========================================
	fmt.Println("========================================")
	fmt.Println("BASIC PUB/SUB")
	fmt.Println("========================================")

	sub := rdb.Subscribe(ctx, "news")
	defer sub.Close()

	// Wait for subscription to be ready
	ch := sub.Channel()

	// Publish from a goroutine
	go func() {
		time.Sleep(100 * time.Millisecond)
		rdb.Publish(ctx, "news", "Breaking: Go 1.22 released!")
		rdb.Publish(ctx, "news", "Redis 7.4 is out now")
		rdb.Publish(ctx, "news", "go-redis v9 announced")
	}()

	// Receive messages
	fmt.Println("Subscribed to 'news' channel. Waiting for messages...")
	for i := 0; i < 3; i++ {
		msg := <-ch
		fmt.Printf("  [%s] %s\n", msg.Channel, msg.Payload)
	}

	// ========================================
	// 2. Pattern Subscription (PSUBSCRIBE)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("PATTERN SUBSCRIPTION (PSUBSCRIBE)")
	fmt.Println("========================================")

	psub := rdb.PSubscribe(ctx, "user:*:events")
	defer psub.Close()

	pch := psub.Channel()

	// Publish events to multiple user channels
	go func() {
		time.Sleep(100 * time.Millisecond)
		rdb.Publish(ctx, "user:100:events", "login")
		rdb.Publish(ctx, "user:200:events", "purchase")
		rdb.Publish(ctx, "user:100:events", "logout")
	}()

	fmt.Println("Subscribed to 'user:*:events' pattern. Waiting for events...")
	for i := 0; i < 3; i++ {
		msg := <-pch
		fmt.Printf("  Pattern: %s | Channel: %s | Event: %s\n",
			msg.Pattern, msg.Channel, msg.Payload)
	}

	// ========================================
	// 3. Multiple Channels
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("MULTIPLE CHANNELS")
	fmt.Println("========================================")

	multiSub := rdb.Subscribe(ctx, "alerts", "info", "debug")
	defer multiSub.Close()

	mch := multiSub.Channel()

	go func() {
		time.Sleep(100 * time.Millisecond)
		rdb.Publish(ctx, "alerts", "CPU usage critical")
		rdb.Publish(ctx, "info", "Backup completed")
		rdb.Publish(ctx, "debug", "Request processed")
	}()

	fmt.Println("Subscribed to alerts, info, debug channels...")
	for i := 0; i < 3; i++ {
		msg := <-mch
		fmt.Printf("  [%s] %s\n", msg.Channel, msg.Payload)
	}

	// ========================================
	// 4. Notification System Example
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("NOTIFICATION SYSTEM EXAMPLE")
	fmt.Println("========================================")

	var wg sync.WaitGroup
	notifications := make(chan string, 10)

	// Subscribe to notifications channel
	notiSub := rdb.Subscribe(ctx, "notifications")
	defer notiSub.Close()

	notiCh := notiSub.Channel()

	// Consumer: reads from Redis pub/sub and forwards to channel
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(notifications)
		for msg := range notiCh {
			notifications <- fmt.Sprintf("Received: %s", msg.Payload)
		}
	}()

	// Producer: simulate sending notifications
	go func() {
		time.Sleep(100 * time.Millisecond)
		rdb.Publish(ctx, "notifications", "New order #1234")
		rdb.Publish(ctx, "notifications", "Order #1234 shipped")
		rdb.Publish(ctx, "notifications", "Order #1234 delivered")
	}()

	// Handler: processes notifications
	wg.Add(1)
	go func() {
		defer wg.Done()
		count := 0
		for noti := range notifications {
			fmt.Printf("  Notification: %s\n", noti)
			count++
			if count >= 3 {
				return
			}
		}
	}()

	wg.Wait()

	// ========================================
	// 5. Unsubscribe
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("UNSUBSCRIBE")
	fmt.Println("========================================")

	unSub := rdb.Subscribe(ctx, "temp-channel")
	unSubCh := unSub.Channel()

	// Start receiving in background
	go func() {
		for range unSubCh {
		}
	}()

	time.Sleep(50 * time.Millisecond)
	rdb.Publish(ctx, "temp-channel", "before unsubscribe")

	err := unSub.Unsubscribe(ctx, "temp-channel")
	if err != nil {
		fmt.Printf("Unsubscribe error: %v\n", err)
	} else {
		fmt.Println("Unsubscribed from 'temp-channel'")
	}

	// Small delay to confirm
	time.Sleep(100 * time.Millisecond)
	rdb.Publish(ctx, "temp-channel", "after unsubscribe")
	fmt.Println("Message after unsubscribe will not be received")

	fmt.Println("\nPub/Sub examples completed!")
}
