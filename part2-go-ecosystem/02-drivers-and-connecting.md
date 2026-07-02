# Database Drivers & Connecting in Go

A database driver is a package that implements the `database/sql/driver` interface. It translates Go function calls into the wire protocol your database speaks. You choose a driver, import it with a blank identifier, and `database/sql` handles the rest.

## What a Driver Does

A driver registers itself when imported. It provides:
- A connection constructor that creates database connections
- Statement preparation and execution
- Result handling and row scanning
- Transaction support

You never call driver functions directly. You call `database/sql` methods, and they delegate to the driver behind the scenes.

## Popular Drivers

| Database | Recommended Driver | Notes |
|---|---|---|
| PostgreSQL | `pgx/v5` | Modern, fastest, native PostgreSQL features |
| PostgreSQL | `lib/pq` | Legacy, deprecated in practice, avoid for new projects |
| MySQL | `go-sql-driver/mysql` | Industry standard, battle-tested |
| SQLite | `modernc.org/sqlite` | Pure Go, no CGO required, cross-compile anywhere |
| SQLite | `mattn/go-sqlite3` | Uses CGO, faster in some benchmarks, harder to cross-compile |
| SQL Server | `go-mssqldb` | Microsoft maintained, supports TDS protocol |
| Oracle | `godror` | Community maintained, uses Oracle Instant Client |

## pgx/v5 Deep Dive

`pgx` is the most popular PostgreSQL driver in Go. It offers two interfaces:

### Interface 1: pgx Native (`pgxpool`)

This is the fast path. `pgxpool` speaks PostgreSQL's binary protocol directly, bypassing `database/sql` entirely. It is faster because:

- **Binary protocol**: Values are sent as binary, not text. No parsing overhead on the Go side.
- **Connection pipeline**: Multiple queries can be in flight simultaneously on one connection.
- **COPY support**: Native `COPY` for bulk inserts, which is 10-50x faster than individual INSERTs.
- **LISTEN/NOTIFY**: Real-time notifications from the database without polling.
- **Type mapping**: Direct mapping to Go types without string conversion.

```go
import "github.com/jackc/pgx/v5/pgxpool"

pool, err := pgxpool.New(ctx, connString)
// Use pool.Query(), pool.QueryRow(), pool.Exec()
```

### Interface 2: database/sql Adapter (`pgx/stdlib`)

This wraps pgx behind the `database/sql` interface. Use this when:

- You are using libraries that require `database/sql` (like `sqlx`, `gorm`, `sqlc` generated code)
- You are migrating from `lib/pq` and want minimal code changes
- You need compatibility with the broader Go ecosystem

```go
import _ "github.com/jackc/pgx/v5/stdlib"

db, err := sql.Open("pgx", connString)
// Use db.Query(), db.QueryRow(), db.Exec()
```

**Performance difference**: In benchmarks, pgx native is typically 15-30% faster than the database/sql adapter for high-throughput workloads. For most applications, the difference is negligible. Choose based on your ecosystem needs, not raw speed.

## Connection String Formats

### PostgreSQL

```
postgres://user:password@localhost:5432/dbname?sslmode=disable
```

Key parameters:

| Parameter | Values | Purpose |
|-----------|--------|---------|
| `sslmode` | `disable`, `require`, `verify-ca`, `verify-full` | SSL/TLS behavior. Use `require` or `verify-full` in production. |
| `connect_timeout` | Seconds (e.g., `5`) | Max time to establish connection. Prevents hanging. |
| `pool_max_conns` | Integer (e.g., `25`) | Max connections in pool (pgxpool only) |
| `pool_min_conns` | Integer (e.g., `5`) | Min idle connections (pgxpool only) |
| `pool_max_conn_lifetime` | Duration (e.g., `5m`) | Max time a connection lives |
| `pool_max_conn_idle_time` | Duration (e.g., `3m`) | Max idle time before close |

### MySQL

```
user:password@tcp(localhost:3306)/dbname?parseTime=true
```

`parseTime=true` is essential — without it, `time.Time` values come back as strings.

### SQLite

```
file:./data.db?cache=shared&mode=rwc
```

Or just a file path: `./data.db`

## Connecting with pgx Native (pgxpool)

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Build connection string
    connString := os.Getenv("DATABASE_URL")
    if connString == "" {
        connString = "postgres://user:password@localhost:5432/mydb?sslmode=disable"
    }

    // Create pool configuration
    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        log.Fatal("parse config:", err)
    }

    // Configure pool settings
    config.MaxConns = 25
    config.MinConns = 5
    config.MaxConnLifetime = 5 * time.Minute
    config.MaxConnIdleTime = 3 * time.Minute
    config.HealthCheckPeriod = 30 * time.Second

    // Create the pool — this validates the connection string but does NOT
    // open any connections yet
    pool, err := pgxpool.NewWithConfig(ctx, config)
    if err != nil {
        log.Fatal("create pool:", err)
    }
    defer pool.Close()

    // Ping verifies the database is reachable
    if err := pool.Ping(ctx); err != nil {
        log.Fatal("ping:", err)
    }
    fmt.Println("Connected to PostgreSQL with pgxpool")

    // Use the pool
    var version string
    err = pool.QueryRow(ctx, "SELECT version()").Scan(&version)
    if err != nil {
        log.Fatal("query:", err)
    }
    fmt.Println("PostgreSQL version:", version)

    // Insert a row
    _, err = pool.Exec(ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) ON CONFLICT DO NOTHING",
        "Bob", "bob@example.com",
    )
    if err != nil {
        log.Fatal("insert:", err)
    }

    // Query multiple rows
    rows, err := pool.Query(ctx, "SELECT id, name, email FROM users ORDER BY id")
    if err != nil {
        log.Fatal("query:", err)
    }
    defer rows.Close()

    for rows.Next() {
        var id int
        var name, email string
        if err := rows.Scan(&id, &name, &email); err != nil {
            log.Fatal("scan:", err)
        }
        fmt.Printf("User %d: %s <%s>\n", id, name, email)
    }
    if err := rows.Err(); err != nil {
        log.Fatal("rows error:", err)
    }
}
```

## Connecting with database/sql + pgx/stdlib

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
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    connString := os.Getenv("DATABASE_URL")
    if connString == "" {
        connString = "postgres://user:password@localhost:5432/mydb?sslmode=disable"
    }

    // sql.Open returns a *sql.DB pool. No connection is opened yet.
    db, err := sql.Open("pgx", connString)
    if err != nil {
        log.Fatal("open:", err)
    }
    defer db.Close()

    // Configure the pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(3 * time.Minute)

    // Ping to verify the connection works
    if err := db.PingContext(ctx); err != nil {
        log.Fatal("ping:", err)
    }
    fmt.Println("Connected to PostgreSQL with database/sql + pgx")

    // Use standard database/sql methods
    var version string
    err = db.QueryRowContext(ctx, "SELECT version()").Scan(&version)
    if err != nil {
        log.Fatal("query:", err)
    }
    fmt.Println("PostgreSQL version:", version)

    // Insert
    _, err = db.ExecContext(ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) ON CONFLICT DO NOTHING",
        "Charlie", "charlie@example.com",
    )
    if err != nil {
        log.Fatal("insert:", err)
    }

    // Query single row
    var name, email string
    err = db.QueryRowContext(ctx,
        "SELECT name, email FROM users WHERE email = $1", "charlie@example.com",
    ).Scan(&name, &email)
    if err != nil {
        log.Fatal("query row:", err)
    }
    fmt.Printf("Found: %s <%s>\n", name, email)

    // Query multiple rows
    rows, err := db.QueryContext(ctx, "SELECT id, name, email FROM users ORDER BY id")
    if err != nil {
        log.Fatal("query:", err)
    }
    defer rows.Close()

    for rows.Next() {
        var id int
        var n, e string
        if err := rows.Scan(&id, &n, &e); err != nil {
            log.Fatal("scan:", err)
        }
        fmt.Printf("User %d: %s <%s>\n", id, n, e)
    }
    if err := rows.Err(); err != nil {
        log.Fatal("rows error:", err)
    }
}
```

## Error Handling

Database connection errors happen. Your code should handle them gracefully.

### Common Errors

```go
db, err := sql.Open("pgx", "postgres://wrong:password@localhost:5432/nodb")
if err != nil {
    // sql.Open only validates the driver name and DSN format.
    // It does NOT connect. So this error is rare.
    log.Fatal("open:", err)
}

// This is where real connection errors surface
err = db.PingContext(ctx)
if err != nil {
    // Possible errors:
    // - connection refused (DB not running)
    // - authentication failed (wrong password)
    // - database does not exist (wrong dbname)
    // - timeout (network issue)
    log.Fatal("ping:", err)
}
```

### Key Insight: `sql.Open` is Lazy

`sql.Open()` does not connect to the database. It parses the connection string and creates a pool handle. Errors here are rare — usually only wrong driver name or malformed DSN.

The real connection happens on the first `Ping()` or first query. Always call `Ping()` after `Open()` to verify connectivity.

### Graceful Degradation

```go
func queryWithRetry(ctx context.Context, db *sql.DB, query string, args ...interface{}) (*sql.Rows, error) {
    var rows *sql.Rows
    var err error

    for attempt := 0; attempt < 3; attempt++ {
        rows, err = db.QueryContext(ctx, query, args...)
        if err == nil {
            return rows, nil
        }

        if ctx.Err() != nil {
            return nil, ctx.Err()
        }

        log.Printf("attempt %d failed: %v, retrying...", attempt+1, err)
        time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
    }

    return nil, fmt.Errorf("all attempts failed: %w", err)
}
```

## Testing Connections

Always verify your connection after opening:

```go
func connectToDB(connString string) (*sql.DB, error) {
    db, err := sql.Open("pgx", connString)
    if err != nil {
        return nil, fmt.Errorf("open: %w", err)
    }

    // Verify the connection is alive
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        db.Close()
        return nil, fmt.Errorf("ping: %w", err)
    }

    return db, nil
}
```

## When to Use Which

| Scenario | Use |
|----------|-----|
| New project, pure PostgreSQL | `pgxpool` (native) |
| Using sqlx, gorm, sqlc | `pgx/stdlib` (database/sql adapter) |
| MySQL exclusively | `go-sql-driver/mysql` with `database/sql` |
| Need portable builds, no CGO | `modernc.org/sqlite` |
| Maximum SQLite performance | `mattn/go-sqlite3` with CGO |

## Summary

1. Import a driver with a blank import: `_ "github.com/jackc/pgx/v5/stdlib"`
2. Open a pool with `sql.Open()` or create one with `pgxpool.New()`
3. Always `Ping()` after opening to verify the connection
4. Configure pool settings before the first query
5. Defer `Close()` on the pool
6. For PostgreSQL, prefer pgx native (`pgxpool`) unless you need `database/sql` compatibility
