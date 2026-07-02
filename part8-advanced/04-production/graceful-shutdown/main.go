package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Create database pool (use background context, not signal context)
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:password@localhost:5432/mydb?sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()

	// Set up routes
	r := gin.Default()
	r.GET("/users", func(c *gin.Context) {
		rows, err := pool.Query(c.Request.Context(), "SELECT id, username, email FROM users")
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var users []map[string]interface{}
		for rows.Next() {
			var id int
			var username, email string
			if err := rows.Scan(&id, &username, &email); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			users = append(users, map[string]interface{}{
				"id": id, "username": username, "email": email,
			})
		}
		c.JSON(200, users)
	})

	// Start HTTP server in a goroutine
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		log.Println("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Block until signal is received
	<-ctx.Done()
	log.Println("Shutdown signal received")

	// Create a deadline for the shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server gracefully
	// This waits for in-flight requests to complete
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}

	// Close database connections
	// pgxpool.Close() waits for all in-use connections to be returned
	pool.Close()

	log.Println("Server exited gracefully")
}

/*
Why graceful shutdown matters:

WITHOUT GRACEFUL SHUTDOWN:
  1. Process receives SIGTERM
  2. OS kills all goroutines immediately
  3. In-flight database queries are cut off mid-execution
  4. Transaction state is corrupted
  5. Connection pool doesn't close cleanly (connection leaks)
  6. Kubernetes sees an abnormal exit, restarts the pod

WITH GRACEFUL SHUTDOWN:
  1. Process receives SIGTERM
  2. signal.NotifyContext cancels the root context
  3. HTTP server stops accepting new requests
  4. In-flight requests finish processing (up to timeout)
  5. Database queries complete normally
  6. Transaction state is consistent
  7. Connection pool closes cleanly
  8. Process exits with code 0

SIGNAL HANDLING:
  - SIGINT (Ctrl+C): Send during development
  - SIGTERM: Sent by Kubernetes/Docker when stopping a container
  - SIGKILL: Cannot be caught, used as last resort

The shutdown timeout should be longer than your longest expected query
but shorter than your Kubernetes terminationGracePeriodSeconds.
*/
