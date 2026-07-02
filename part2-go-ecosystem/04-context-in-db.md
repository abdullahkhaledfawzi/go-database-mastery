# Context in Database Operations

Every `database/sql` method has a context-aware variant: `ExecContext`, `QueryContext`, `QueryRowContext`. These are not optional extras — they are the correct way to interact with databases in Go. Understanding context is essential for building robust, responsive applications.

## What Context Does

A `context.Context` carries three things through your call chain:

### 1. Timeout / Deadline

Cancel a query if it takes too long. Without this, a slow query blocks the goroutine indefinitely, and under load you run out of goroutines.

### 2. Cancellation

Cancel a query when the client disconnects, the user navigates away, or the application is shutting down. No point finishing work nobody is waiting for.

### 3. Values

Pass metadata like request IDs, user authentication info, or tracing spans. The database driver can use these for logging and diagnostics.

## Timeout Example

```go
package main

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
    db, err := sql.Open("pgx", "postgres://user:password@localhost:5432/mydb?sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    if err := db.PingContext(context.Background()); err != nil {
        log.Fatal(err)
    }

    // Query with a 3-second timeout
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()

    var result string
    err = db.QueryRowContext(ctx, "SELECT pg_sleep(5)").Scan(&result)
    if err != nil {
        // Check if it was a timeout
        if ctx.Err() == context.DeadlineExceeded {
            fmt.Println("Query timed out after 3 seconds")
        } else {
            log.Fatal("query error:", err)
        }
    }
}
```

Without `WithTimeout`, the query would block for 5 seconds (or longer). With it, the context cancels after 3 seconds and the query returns immediately with an error.

**Important**: After `cancel()` is called (either explicitly or by the timeout), the context is done. The `defer cancel()` call is good practice even with timeouts — it releases resources immediately rather than waiting for the garbage collector.

## Cancellation Example

When an HTTP client disconnects, the request context is cancelled. Pass it through to database queries so they stop immediately:

```go
package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

func init() {
    var err error
    db, err = sql.Open("pgx", "postgres://user:password@localhost:5432/mydb?sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
    // r.Context() is cancelled when the client disconnects
    ctx := r.Context()

    // Add a timeout on top of the request context
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    email := r.URL.Query().Get("email")
    if email == "" {
        http.Error(w, "email required", http.StatusBadRequest)
        return
    }

    var user User
    err := db.QueryRowContext(ctx,
        "SELECT id, name, email FROM users WHERE email = $1", email,
    ).Scan(&user.ID, &user.Name, &user.Email)
    if err != nil {
        if err == sql.ErrNoRows {
            http.Error(w, "user not found", http.StatusNotFound)
            return
        }
        // Check if context was cancelled (client disconnected)
        if ctx.Err() != nil {
            fmt.Println("Client disconnected, aborting query")
            return
        }
        log.Println("database error:", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}

func main() {
    http.HandleFunc("/user", getUserHandler)
    fmt.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

The key pattern: `r.Context()` propagates cancellation from the client. If the user closes their browser tab, the context is cancelled, and the database query stops. No wasted resources.

## Why pgx Native Uses Context Everywhere

pgx's native API (`pgxpool`) was designed with context as a first-class citizen. Every method requires a context:

```go
pool.Query(ctx, "SELECT * FROM users")
pool.QueryRow(ctx, "SELECT * FROM users WHERE id = $1", 1)
pool.Exec(ctx, "INSERT INTO users (name) VALUES ($1)", "Alice")
```

This is not bureaucracy — it enables:

- **Cancellation**: pgx can send a PostgreSQL cancel message to the server, not just drop the connection. The server actually stops the query.
- **Binary protocol integration**: pgx uses the extended query protocol with context-aware message sending.
- **LISTEN/NOTIFY**: Context controls the lifetime of notification listeners.
- **COPY**: Context controls bulk data transfer timeouts.

With `database/sql`, context support is bolted on. The driver interface was designed before context was in the standard library. pgx native was built with context from day one.

## Best Practices

### 1. ALWAYS Use Context Variants

```go
// Bad — no context, no timeout, no cancellation
rows, err := db.Query("SELECT * FROM users")

// Good — context with timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
rows, err := db.QueryContext(ctx, "SELECT * FROM users")
```

The non-context methods exist only for backward compatibility. Do not use them in new code.

### 2. Set Reasonable Timeouts

```go
// Too short — queries fail unnecessarily
ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)

// Too long — slow queries block goroutines for too long
ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)

// Just right — enough for normal queries, catches pathological cases
ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
```

Guidelines by query type:

| Query Type | Recommended Timeout |
|-----------|-------------------|
| Simple SELECT | 1-3 seconds |
| Complex analytical query | 10-30 seconds |
| Bulk INSERT/UPDATE | 30-60 seconds |
| Schema migration | 5-10 minutes (via separate context) |

### 3. Never Store DB Connections in Context

```go
// Wrong — DB connections do not belong in context
ctx = context.WithValue(ctx, "db", db)

// Right — pass DB as a function parameter
func getUser(ctx context.Context, db *sql.DB, id int) (*User, error) {
    // ...
}
```

Context values are for request-scoped metadata, not application dependencies.

### 4. Check `ctx.Err()` After Errors

```go
rows, err := db.QueryContext(ctx, "SELECT * FROM users")
if err != nil {
    if ctx.Err() == context.DeadlineExceeded {
        log.Println("query timed out")
        return
    }
    if ctx.Err() == context.Canceled {
        log.Println("request cancelled")
        return
    }
    log.Println("database error:", err)
    return
}
```

Context errors and database errors are separate concerns. Distinguish between them to handle each correctly.

### 5. Propagate Context Through Function Calls

```go
func GetAllUsers(ctx context.Context, db *sql.DB) ([]User, error) {
    return queryUsers(ctx, db)
}

func queryUsers(ctx context.Context, db *sql.DB) ([]User, error) {
    rows, err := db.QueryContext(ctx, "SELECT id, name FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name); err != nil {
            return nil, err
        }
        users = append(users, u)
    }
    return users, rows.Err()
}
```

Context flows through the entire call chain. Every function that might block accepts a context.

### 6. Context With Values for Tracing

```go
type contextKey string

const requestIDKey contextKey = "requestID"

func handler(w http.ResponseWriter, r *http.Request) {
    reqID := r.Header.Get("X-Request-ID")
    ctx := context.WithValue(r.Context(), requestIDKey, reqID)

    // Pass ctx to database queries
    db.QueryContext(ctx, "SELECT * FROM users")
}

// In a custom logger or middleware:
func logQuery(ctx context.Context, query string) {
    if reqID, ok := ctx.Value(requestIDKey).(string); ok {
        fmt.Printf("[request:%s] %s\n", reqID, query)
    }
}
```

## Full Code Example: Context with Connection Pool

This example shows a complete program combining context, connection pooling, timeout handling, and proper error management:

```go
package main

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "os"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
    connString := os.Getenv("DATABASE_URL")
    if connString == "" {
        connString = "postgres://user:password@localhost:5432/mydb?sslmode=disable"
    }

    // Create and configure pool
    db, err := sql.Open("pgx", connString)
    if err != nil {
        log.Fatal("open:", err)
    }
    defer db.Close()

    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(10)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(3 * time.Minute)

    // Connection check with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        log.Fatal("ping:", err)
    }
    fmt.Println("Connected")

    // Create test table
    ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    _, err = db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS products (
            id SERIAL PRIMARY KEY,
            name TEXT NOT NULL,
            price DECIMAL(10,2) NOT NULL,
            stock INT DEFAULT 0,
            updated_at TIMESTAMP DEFAULT NOW()
        )
    `)
    if err != nil {
        log.Fatal("create table:", err)
    }

    // Seed data
    products := []struct {
        name  string
        price float64
        stock int
    }{
        {"Widget", 9.99, 100},
        {"Gadget", 24.99, 50},
        {"Doohickey", 4.99, 200},
    }

    for _, p := range products {
        ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
        _, err = db.ExecContext(ctx,
            "INSERT INTO products (name, price, stock) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING",
            p.name, p.price, p.stock,
        )
        cancel()
        if err != nil {
            log.Fatal("seed:", err)
        }
    }
    fmt.Println("Data seeded")

    // Demonstrate context timeout
    demonstrateTimeout(db)

    // Demonstrate context cancellation
    demonstrateCancellation(db)

    // Demonstrate context with values (tracing)
    demonstrateTracing(db)

    // Final stats
    stats := db.Stats()
    fmt.Printf("\nPool: %d open, %d in use, %d idle, %d wait count\n",
        stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount)
}

func demonstrateTimeout(db *sql.DB) {
    fmt.Println("\n--- Context Timeout Demo ---")

    // Very short timeout — likely to fail on a slow query
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
    defer cancel()

    var name string
    err := db.QueryRowContext(ctx,
        "SELECT name FROM products WHERE id = 1",
    ).Scan(&name)

    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            fmt.Println("Query timed out (expected with 1ms timeout)")
        } else {
            fmt.Printf("Other error: %v\n", err)
        }
    } else {
        fmt.Println("Query succeeded:", name)
    }
}

func demonstrateCancellation(db *sql.DB) {
    fmt.Println("\n--- Context Cancellation Demo ---")

    ctx, cancel := context.WithCancel(context.Background())

    // Cancel immediately
    cancel()

    var name string
    err := db.QueryRowContext(ctx,
        "SELECT name FROM products WHERE id = 1",
    ).Scan(&name)

    if err != nil {
        if ctx.Err() == context.Canceled {
            fmt.Println("Query cancelled (expected)")
        } else {
            fmt.Printf("Other error: %v\n", err)
        }
    }
}

func demonstrateTracing(db *sql.DB) {
    fmt.Println("\n--- Context Values (Tracing) Demo ---")

    type contextKey string
    const traceIDKey contextKey = "traceID"

    // Add trace ID to context
    ctx := context.Background()
    ctx = context.WithValue(ctx, traceIDKey, "req-abc-123")

    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    rows, err := db.QueryContext(ctx, "SELECT id, name, price FROM products ORDER BY id")
    if err != nil {
        log.Fatal("query:", err)
    }
    defer rows.Close()

    // Simulate logging with trace ID
    traceID := ctx.Value(traceIDKey).(string)
    fmt.Printf("[trace:%s] Querying products...\n", traceID)

    for rows.Next() {
        var id int
        var name string
        var price float64
        if err := rows.Scan(&id, &name, &price); err != nil {
            log.Fatal("scan:", err)
        }
        fmt.Printf("[trace:%s] Product %d: %s ($%.2f)\n", traceID, id, name, price)
    }
    if err := rows.Err(); err != nil {
        log.Fatal("rows:", err)
    }
}
```

## Context Lifecycle Summary

```
Request arrives
  │
  ├─ ctx := r.Context()                    // From HTTP request
  │
  ├─ ctx, cancel := context.WithTimeout(ctx, 5*time.Second)  // Add timeout
  │   └─ defer cancel()                    // Always defer cancel
  │
  ├─ db.QueryContext(ctx, "SELECT ...")    // Pass context to DB
  │   │
  │   ├─ ctx still valid → query executes
  │   ├─ timeout exceeded → query cancelled, returns error
  │   └─ cancel() called → query cancelled, returns error
  │
  └─ Process result
```

## Summary

| Practice | Why |
|----------|-----|
| Always use `*Context` variants | Timeout and cancellation support |
| Set reasonable timeouts | Prevents resource exhaustion |
| Propagate `r.Context()` in handlers | Client disconnects cancel queries |
| Check `ctx.Err()` after errors | Distinguish timeout from DB errors |
| Never store connections in context | Context is for request metadata |
| Defer `cancel()` immediately | Releases resources eagerly |
