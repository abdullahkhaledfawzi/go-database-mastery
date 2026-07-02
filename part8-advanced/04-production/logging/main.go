package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
)

type contextKey struct{}

// QueryLogger wraps pgx logging with structured logging and slow query detection.
// It implements the tracelog.Logger interface (pgx v5).
type QueryLogger struct {
	logger    *slog.Logger
	slowLimit time.Duration
}

// NewQueryLogger creates a logger that flags queries slower than the limit.
func NewQueryLogger(logger *slog.Logger, slowLimit time.Duration) *QueryLogger {
	return &QueryLogger{
		logger:    logger,
		slowLimit: slowLimit,
	}
}

// Log implements tracelog.Logger interface.
func (l *QueryLogger) Log(ctx context.Context, level tracelog.LogLevel, msg string, data map[string]any) {
	attrs := make([]slog.Attr, 0, len(data))
	for k, v := range data {
		attrs = append(attrs, slog.Any(k, v))
	}

	// Extract request ID from context if present
	if reqID, ok := ctx.Value(contextKey{}).(string); ok {
		attrs = append(attrs, slog.String("request_id", reqID))
	}

	// Detect slow queries
	if queryTime, ok := data["time"]; ok {
		if duration, ok := queryTime.(time.Duration); ok && duration > l.slowLimit {
			l.logger.LogAttrs(ctx, slog.LevelWarn, "SLOW QUERY DETECTED", attrs...)
		}
	}

	switch level {
	case tracelog.LogLevelError:
		l.logger.LogAttrs(ctx, slog.LevelError, msg, attrs...)
	case tracelog.LogLevelWarn:
		l.logger.LogAttrs(ctx, slog.LevelWarn, msg, attrs...)
	case tracelog.LogLevelInfo:
		l.logger.LogAttrs(ctx, slog.LevelInfo, msg, attrs...)
	case tracelog.LogLevelDebug:
		l.logger.LogAttrs(ctx, slog.LevelDebug, msg, attrs...)
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// Configure pgx with our custom logger
	config, err := pgxpool.ParseConfig("postgres://postgres:password@localhost:5432/mydb?sslmode=disable")
	if err != nil {
		logger.Error("Failed to parse config", "error", err)
		os.Exit(1)
	}

	// Attach our query logger via tracelog (pgx v5 tracing API)
	// Queries slower than 1 second are flagged as slow
	config.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger:   NewQueryLogger(logger, 1*time.Second),
		LogLevel: tracelog.LogLevelDebug,
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		logger.Error("Failed to create pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Simulate a request with request ID propagation
	ctx := context.Background()
	ctx = context.WithValue(ctx, contextKey{}, "req-abc-123")

	// This query will be logged with the request ID
	var count int
	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		logger.Error("Query failed", "error", err)
	}

	logger.Info("Application started", "port", 8080)
}


/*
Database query logging patterns:

STRUCTURED LOGGING:
  - Use log/slog (Go 1.21+) instead of log.Printf
  - JSON output is parseable by log aggregators (ELK, Datadog, CloudWatch)
  - Include context: request_id, user_id, trace_id

SLOW QUERY DETECTION:
  - Log queries that exceed a threshold (e.g., 1 second)
  - In production, alert on slow queries
  - Often the first sign of missing indexes or N+1 problems

PGX LOGGING (v5):
  - pgx v5 uses the tracelog package for query logging
  - Set config.ConnConfig.Tracer to a tracelog.TraceLog instance
  - Set LogLevel on the TraceLog struct to control verbosity:
    - LogLevelError: Only errors
    - LogLevelWarn: Warnings + errors
    - LogLevelInfo: All queries (production)
    - LogLevelDebug: All queries + binary protocol details (development)

REQUEST ID PROPAGATION:
  - Generate a unique ID per HTTP request
  - Pass it through context to database calls
  - Correlate slow queries back to specific requests

PRODUCTION SETTINGS:
  - LogLevel: tracelog.LogLevelInfo (not Debug - too noisy)
  - Slow query threshold: 1-5 seconds depending on workload
  - Sample 10% of queries in high-traffic systems to reduce log volume
*/
