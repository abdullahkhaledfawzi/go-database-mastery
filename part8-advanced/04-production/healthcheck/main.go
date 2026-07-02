package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HealthResponse represents the health check output.
type HealthResponse struct {
	Status string      `json:"status"`
	DB     DBPoolStats `json:"db"`
}

// DBPoolStats mirrors pgxpool statistics.
type DBPoolStats struct {
	OpenConnections int `json:"open_connections"`
	InUse           int `json:"in_use"`
	Idle            int `json:"idle"`
	MaxConns        int `json:"max_conns"`
	WaitCount       int64 `json:"wait_count"`
	WaitDuration    string `json:"wait_duration"`
}

// healthCheckHandler pings the database and returns pool statistics.
func healthCheckHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		// Ping the database to verify connectivity
		if err := pool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(HealthResponse{
				Status: "unhealthy",
			})
			return
		}

		// Gather pool statistics
		stats := pool.Stat()

		resp := HealthResponse{
			Status: "healthy",
			DB: DBPoolStats{
				OpenConnections: int(stats.TotalConns()),
				InUse:           int(stats.AcquiredConns()),
				Idle:            int(stats.IdleConns()),
				MaxConns:        int(stats.MaxConns()),
				WaitCount:       stats.EmptyAcquireCount(),
				WaitDuration:    stats.AcquireDuration().String(),
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func main() {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, "postgres://postgres:password@localhost:5432/mydb?sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to create pool: %v", err)
	}
	defer pool.Close()

	http.HandleFunc("/health", healthCheckHandler(pool))

	log.Println("Server starting on :8080")
	log.Println("Health check: http://localhost:8080/health")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

/*
Health checks are critical for production deployments:

KUBERNETES:
  - readinessProbe: Is the pod ready to receive traffic?
  - livenessProbe: Is the pod alive or should it be restarted?
  - startupProbe: Has the pod finished starting?

LOAD BALANCERS:
  - AWS ALB health checks remove unhealthy instances from the target group
  - If your DB is down, the health check fails, and traffic stops flowing
    to this instance, giving other healthy instances a chance to serve.

WHAT TO CHECK:
  - Database connectivity (ping)
  - Connection pool health (stats)
  - Response time (detect slow databases)
  - Disk space (for stateful sets)

EXAMPLE k8s CONFIG:
  readinessProbe:
    httpGet:
      path: /health
      port: 8080
    initialDelaySeconds: 5
    periodSeconds: 10
  livenessProbe:
    httpGet:
      path: /health
      port: 8080
    initialDelaySeconds: 15
    periodSeconds: 20
*/
