# Connection Pooling Deep Dive

A connection pool is a cache of database connections maintained so they can be reused. Instead of opening a new TCP connection, performing the PostgreSQL handshake, and authenticating for every query, you grab an existing idle connection from the pool, use it, and return it.

## Why Pooling Matters

Every new database connection involves:

1. **TCP handshake** — SYN, SYN-ACK, ACK (~1-5ms on localhost, more over network)
2. **SSL negotiation** — if using encrypted connections (~5-20ms)
3. **PostgreSQL authentication** — SCRAM-SHA-256 challenge/response (~2-10ms)
4. **Backend setup** — allocate server-side memory, set session parameters (~1-5ms)

Total cost per connection: **~10-50ms**. At 1000 requests/second, that is 10-50 seconds of wasted time per second if you connect fresh each time.

With a pool, connections are pre-established. Grabbing one takes microseconds.

## How Go's database/sql Pool Works

### `sql.Open()` Creates the Pool

When you call `sql.Open()`, Go creates a pool manager but **does not open any database connections**. It just sets up the bookkeeping.

```go
db, err := sql.Open("pgx", connString)
// Pool exists, but zero connections to the database
```

### First Query Opens a Connection

The first time you call `Exec`, `Query`, or `QueryRow`, the pool checks out a connection. Since none exist yet, it creates one:

```go
var version string
err = db.QueryRow("SELECT version()").Scan(&version)
// Pool now has one connection. It was created just now.
```

### Connections Are Returned After Use

When the query finishes, the connection goes back to the idle pool:

```
Request 1: checkout conn1 → query → return conn1 to pool
Request 2: checkout conn1 → query → return conn1 to pool
Request 3: checkout conn1 → query → return conn1 to pool
```

One connection handles all three requests sequentially.

### Concurrent Requests Create More Connections

If two requests arrive simultaneously, the pool creates a second connection:

```
Request 1: checkout conn1 → query...
Request 2: checkout conn2 → query...  (conn1 is busy, need new one)
Request 1: return conn1
Request 2: return conn2
```

Both return to the idle pool. The third request reuses one of them.

### Idle Connections Stay Alive

Connections sit in the idle pool until:
- They are checked out by a new request
- They exceed `MaxConnIdleTime` and are closed
- They exceed `MaxConnLifetime` and are closed
- The pool is closed via `db.Close()`

## Pool Configuration

```go
// Maximum number of open connections to the database.
// Default: 0 = unlimited. This is dangerous — you can exhaust database connections.
db.SetMaxOpenConns(25)

// Maximum number of idle connections kept in the pool.
// Default: 2. Too low for production — causes constant connection churn.
db.SetMaxIdleConns(5)

// Maximum time a connection can exist before being closed.
// Prevents stale connections from accumulating after database restarts or network changes.
db.SetConnMaxLifetime(5 * time.Minute)

// Maximum time an idle connection stays in the pool before being closed.
// Frees resources when traffic drops.
db.SetConnMaxIdleTime(3 * time.Minute)
```

### Tuning Guidelines

| Setting | Starting Point | Why |
|---------|---------------|-----|
| `MaxOpenConns` | 25 | PostgreSQL default max_connections is 100. Keep headroom for other clients. |
| `MaxIdleConns` | 10 | Enough to handle burst traffic without creating new connections. |
| `ConnMaxLifetime` | 5 minutes | Catches stale connections from network changes or DB restarts. |
| `ConnMaxIdleTime` | 3 minutes | Releases connections when traffic is low. |

### What Happens With Different Pool Sizes

Imagine 100 concurrent requests, each taking 10ms:

**MaxOpenConns = 25**:
```
Time 0ms:    25 requests get connections, 75 wait
Time 10ms:   25 connections return, 25 more get them, 50 wait
Time 20ms:   25 more finish, 25 more start, 25 wait
Time 30ms:   25 more finish, 25 more start, 0 wait
Time 40ms:   All done. Total time: ~40ms
```

**MaxOpenConns = 100** (or unlimited):
```
Time 0ms:    All 100 get connections
Time 10ms:   All done. Total time: ~10ms
```

Unlimited is faster, but 100 simultaneous connections to one database server is fine. What about 10,000? That overwhelms PostgreSQL. The limit protects both your application and the database.

**MaxOpenConns = 1**:
```
All requests are serialized. 100 requests × 10ms = 1000ms total.
```

Sequential. Slow. But safe for debugging.

## Monitoring Pool Stats

`db.Stats()` returns a `PoolStats` struct with detailed metrics:

```go
stats := db.Stats()
fmt.Printf("Open connections:    %d\n", stats.OpenConnections)
fmt.Printf("In use:             %d\n", stats.InUse)
fmt.Printf("Idle:               %d\n", stats.Idle)
fmt.Printf("Wait count:         %d\n", stats.WaitCount)
fmt.Printf("Wait duration:      %v\n", stats.WaitDuration)
fmt.Printf("Max idle closed:    %d\n", stats.MaxIdleClosed)
fmt.Printf("Max idle time closed: %d\n", stats.MaxIdleTimeClosed)
fmt.Printf("Max lifetime closed:  %d\n", stats.MaxLifetimeClosed)
```

| Metric | Meaning |
|--------|---------|
| `OpenConnections` | Total connections currently open (in use + idle) |
| `InUse` | Connections currently handling a query |
| `Idle` | Connections waiting in the pool |
| `WaitCount` | Number of times a connection was requested but none available |
| `WaitDuration` | Total time spent waiting for a connection |
| `MaxIdleClosed` | Idle connections closed because pool was full |
| `MaxIdleTimeClosed` | Idle connections closed because they exceeded idle time |
| `MaxLifetimeClosed` | Connections closed because they exceeded max lifetime |

**`WaitCount > 0`** means your pool is too small — requests are waiting for connections.

**`WaitDuration` growing** means requests are spending significant time in the queue.

## Common Pitfalls

### 1. Forgetting to Set MaxOpenConns

```go
db, _ := sql.Open("pgx", connString)
// MaxOpenConns defaults to 0 (unlimited!)
// Under load, this opens hundreds of connections and crashes PostgreSQL
```

Always set `MaxOpenConns`. The default of unlimited is a trap.

### 2. MaxIdleConns Too Low

```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(2) // Only 2 idle connections kept

// Traffic spike: 25 requests hit simultaneously
// 2 get idle connections, 23 create new connections
// After requests finish: 25 idle connections, pool keeps only 2
// Next spike: 23 more create new connections again
```

This causes constant connection creation and destruction. Set `MaxIdleConns` close to `MaxOpenConns`.

### 3. Connection Leaks: Forgetting `rows.Close()`

```go
func getUsers(db *sql.DB) ([]User, error) {
    rows, err := db.QueryContext(ctx, "SELECT id, name FROM users")
    if err != nil {
        return nil, err
    }
    // rows is NEVER closed!

    var users []User
    for rows.Next() {
        var u User
        rows.Scan(&u.ID, &u.Name)
        users = append(users, u)
    }
    return users, nil
}
```

Every call to this function leaks a connection. The pool eventually runs out. Always `defer rows.Close()` immediately after a successful `Query`:

```go
rows, err := db.QueryContext(ctx, "SELECT id, name FROM users")
if err != nil {
    return nil, err
}
defer rows.Close()
```

### 4. Setting ConnMaxLifetime Too Long

```go
db.SetConnMaxLifetime(24 * time.Hour) // Too long
```

If the database restarts, those connections become stale. Queries fail until they are naturally garbage collected. Keep lifetime under 5 minutes.

### 5. Not Checking rows.Err()

```go
for rows.Next() {
    // process
}
// Forgot to check rows.Err()
```

Errors during iteration (network issues, cancelled context) are silently lost. Always check:

```go
for rows.Next() {
    // process
}
if err := rows.Err(); err != nil {
    return nil, err
}
```

## Full Code Example: Properly Configured Pool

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

    db, err := sql.Open("pgx", connString)
    if err != nil {
        log.Fatal("open:", err)
    }
    defer db.Close()

    // Configure the connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(10)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(3 * time.Minute)

    // Verify connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        log.Fatal("ping:", err)
    }
    fmt.Println("Connected with pool configured")

    // Create a table for testing
    _, err = db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS orders (
            id SERIAL PRIMARY KEY,
            customer TEXT NOT NULL,
            amount DECIMAL(10,2) NOT NULL,
            status TEXT DEFAULT 'pending',
            created_at TIMESTAMP DEFAULT NOW()
        )
    `)
    if err != nil {
        log.Fatal("create table:", err)
    }

    // Simulate concurrent workload
    done := make(chan struct{})
    for i := 0; i < 50; i++ {
        go func(n int) {
            defer func() { done <- struct{}{} }()
            ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
            defer cancel()

            // Insert
            _, err := db.ExecContext(ctx,
                "INSERT INTO orders (customer, amount) VALUES ($1, $2)",
                fmt.Sprintf("Customer-%d", n), float64(n)*10.50,
            )
            if err != nil {
                log.Printf("goroutine %d insert error: %v", n, err)
                return
            }

            // Query
            var count int
            err = db.QueryRowContext(ctx,
                "SELECT COUNT(*) FROM orders WHERE customer = $1",
                fmt.Sprintf("Customer-%d", n),
            ).Scan(&count)
            if err != nil {
                log.Printf("goroutine %d query error: %v", n, err)
                return
            }

            fmt.Printf("goroutine %d: found %d orders\n", n, count)
        }(i)
    }

    // Wait for all goroutines
    for i := 0; i < 50; i++ {
        <-done
    }

    // Print pool stats
    stats := db.Stats()
    fmt.Println("\n--- Pool Stats ---")
    fmt.Printf("Open connections:      %d\n", stats.OpenConnections)
    fmt.Printf("In use:                %d\n", stats.InUse)
    fmt.Printf("Idle:                  %d\n", stats.Idle)
    fmt.Printf("Wait count:            %d\n", stats.WaitCount)
    fmt.Printf("Wait duration:         %v\n", stats.WaitDuration)
    fmt.Printf("Max idle closed:       %d\n", stats.MaxIdleClosed)
    fmt.Printf("Max idle time closed:  %d\n", stats.MaxIdleTimeClosed)
    fmt.Printf("Max lifetime closed:   %d\n", stats.MaxLifetimeClosed)
}
```

## Pool Configuration with pgxpool

If you use pgx native instead of database/sql, configuration works differently:

```go
config, err := pgxpool.ParseConfig(connString)
if err != nil {
    log.Fatal(err)
}

config.MaxConns = 25
config.MinConns = 10
config.MaxConnLifetime = 5 * time.Minute
config.MaxConnIdleTime = 3 * time.Minute
config.HealthCheckPeriod = 30 * time.Second

pool, err := pgxpool.NewWithConfig(ctx, config)
if err != nil {
    log.Fatal(err)
}
defer pool.Close()

// pgxpool has its own stats
stats := pool.Stat()
fmt.Printf("Total connections: %d\n", stats.TotalConns())
fmt.Printf("Idle connections:  %d\n", stats.IdleConns())
fmt.Printf("Acquired count:   %d\n", stats.AcquireCount())
fmt.Printf("Acquire duration: %v\n", stats.AcquireDuration())
```

## Summary

| Concept | Key Point |
|---------|-----------|
| `sql.Open()` | Creates pool, no connections |
| First query | Opens first connection |
| `MaxOpenConns` | Must set. Default unlimited is dangerous. |
| `MaxIdleConns` | Set close to MaxOpenConns to avoid churn |
| `ConnMaxLifetime` | 5 minutes. Catches stale connections. |
| `ConnMaxIdleTime` | 3 minutes. Frees unused resources. |
| `db.Stats()` | Monitor pool health |
| `defer rows.Close()` | Always. Prevents connection leaks. |
| `rows.Err()` | Always check after iteration |
