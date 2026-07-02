# The database/sql Package — Go's Database Interface

Go's standard library ships with `database/sql`, a general-purpose interface for SQL databases. It provides a consistent API regardless of which database you use — PostgreSQL, MySQL, SQLite, or anything else. You never interact with the database directly; instead, you talk to `database/sql`, and a driver handles the rest.

## Key Types

### `*sql.DB` — The Connection Pool

`DB` is **not** a single database connection. It is a **pool** of connections managed internally by Go. When you call `sql.Open()`, you get a `DB` handle and zero connections are established. Connections are created lazily on first use and reused across requests.

`DB` is safe for concurrent use. Multiple goroutines can call methods on the same `DB` simultaneously without any external synchronization. This is one of its most important properties.

### `*sql.Conn` — A Single Connection

A `Conn` represents a single database connection obtained from the pool. You get one via `db.Conn(ctx)`. You almost never need this type directly — `DB` handles connection management for you. Use it only when you need to ensure a series of operations run on the same physical connection.

### `*sql.Tx` — A Transaction

`Tx` represents a database transaction. You get one via `db.BeginTx(ctx, opts)`. Once inside a transaction, all queries run on the same connection and can be committed or rolled back atomically.

### `*sql.Stmt` — A Prepared Statement

A prepared statement is a SQL query that has been parsed and compiled by the database server, ready to be executed multiple times with different parameters. You create one via `db.PrepareContext(ctx, sql)` or inline via `db.ExecContext(ctx, sql, args...)`.

### `*sql.Row` — A Single Row Result

Returned by `QueryRowContext()`. It holds a single row from a query result. You read it with `Scan()`.

### `*sql.Rows` — Multiple Row Results

Returned by `QueryContext()`. It iterates over multiple rows with `Next()` and reads each with `Scan()`. You **must** call `Rows.Close()` when done (or defer it immediately after calling `QueryContext`).

## How Drivers Register

Go uses a plugin-style registration system. A driver package registers itself in its `init()` function. You trigger this registration by importing the driver with a blank identifier:

```go
import _ "github.com/jackc/pgx/v5/stdlib"
```

This blank import calls `init()` inside the pgx package, which registers the driver name `"pgx"` with `database/sql`. After that, you can open a connection using that name:

```go
db, err := sql.Open("pgx", connString)
```

You never import the driver in normal code — the blank import is the only line you need. Some driver packages document this pattern with a comment:

```go
// Import the pgx driver
_ "github.com/jackc/pgx/v5/stdlib"
```

## The Three Core Methods

These are the methods you will use 99% of the time.

### `db.ExecContext(ctx, sql, args...)` — INSERT, UPDATE, DELETE

Executes a statement that does not return rows. Returns a `Result` (which gives you `LastInsertId()` and `RowsAffected()`) and an error.

```go
result, err := db.ExecContext(ctx,
    "INSERT INTO users (name, email) VALUES ($1, $2)",
    "Alice", "alice@example.com",
)
if err != nil {
    log.Fatal(err)
}

id, _ := result.LastInsertId()
rows, _ := result.RowsAffected()
fmt.Printf("Inserted user %d, rows affected: %d\n", id, rows)
```

### `db.QueryContext(ctx, sql, args...)` — SELECT (multiple rows)

Executes a query that returns multiple rows. Returns `*Rows` and an error. You must defer `rows.Close()` immediately.

```go
rows, err := db.QueryContext(ctx,
    "SELECT id, name, email FROM users WHERE active = $1", true,
)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

for rows.Next() {
    var id int
    var name, email string
    if err := rows.Scan(&id, &name, &email); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("User %d: %s <%s>\n", id, name, email)
}

if err := rows.Err(); err != nil {
    log.Fatal(err)
}
```

### `db.QueryRowContext(ctx, sql, args...)` — SELECT (single row)

Executes a query expected to return exactly one row. Returns `*Row` (not `*Rows`). There is no `Close()` to call — it is designed for one-shot reads.

```go
var name string
err := db.QueryRowContext(ctx,
    "SELECT name FROM users WHERE id = $1", 1,
).Scan(&name)
if err != nil {
    if err == sql.ErrNoRows {
        fmt.Println("No user found")
    } else {
        log.Fatal(err)
    }
}
fmt.Println("Name:", name)
```

## The `Scan()` Method

`Scan()` reads the columns from a row and assigns them to Go variables. The number and types of variables must match the columns in your query. If you scan 3 columns, you must pass 3 pointers.

```go
var id int
var name string
var email string

err := row.Scan(&id, &name, &email)
```

Scan handles type conversions automatically: database integers map to Go `int`, strings to `string`, timestamps to `time.Time`, and so on.

## NULL Handling

SQL databases have a concept of `NULL` that is distinct from an empty string or zero. Go's zero-value for `string` is `""`, not `NULL`. To distinguish between NULL and a real value, use the `sql.Null*` types:

```go
import "database/sql"

var name sql.NullString
var age sql.NullInt64
var active sql.NullBool
var createdAt sql.NullTime

err := row.Scan(&name, &age, &active, &createdAt)
if err != nil {
    log.Fatal(err)
}

if name.Valid {
    fmt.Println("Name:", name.String)
} else {
    fmt.Println("Name is NULL")
}

if age.Valid {
    fmt.Println("Age:", age.Int64)
} else {
    fmt.Println("Age is NULL")
}
```

Each `Null*` type has two fields:
- `Valid bool` — true if the value is not NULL
- The actual value (`String`, `Int64`, `Bool`, `Time`)

**Why NULL matters:** An empty string `""` means the user set the field to nothing. `NULL` means the field was never set. These are semantically different in SQL and in your application logic.

## Error Handling Patterns

### `sql.ErrNoRows`

When `QueryRowContext` finds no matching row, `Scan()` returns `sql.ErrNoRows`. Always check for this specific error:

```go
var name string
err := db.QueryRowContext(ctx, "SELECT name FROM users WHERE id = $1", 999).Scan(&name)
if err != nil {
    switch {
    case err == sql.ErrNoRows:
        fmt.Println("No user with that ID")
    default:
        log.Fatal(err)
    }
}
```

### Checking `rows.Err()` after iteration

After the `rows.Next()` loop finishes, always check `rows.Err()` for errors that occurred during iteration:

```go
for rows.Next() {
    // process row
}
if err := rows.Err(); err != nil {
    log.Fatal(err)
}
```

### Context cancellation

If the context is cancelled or its deadline is exceeded, the query returns `context.DeadlineExceeded` or `context.Canceled`. Always check `ctx.Err()` after a database error to distinguish context issues from database issues.

## Full Code Example

This example demonstrates connecting, creating a table, inserting data, querying a single row, and querying multiple rows:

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
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Open a connection pool. No connection is established yet.
    db, err := sql.Open("pgx", "postgres://user:password@localhost:5432/mydb?sslmode=disable")
    if err != nil {
        log.Fatal("open:", err)
    }
    defer db.Close()

    // Verify the connection actually works
    if err := db.PingContext(ctx); err != nil {
        log.Fatal("ping:", err)
    }
    fmt.Println("Connected to database")

    // Create a table
    _, err = db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            name TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            active BOOLEAN DEFAULT true,
            created_at TIMESTAMP DEFAULT NOW()
        )
    `)
    if err != nil {
        log.Fatal("create table:", err)
    }
    fmt.Println("Table ready")

    // Insert a row
    result, err := db.ExecContext(ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) ON CONFLICT DO NOTHING",
        "Alice", "alice@example.com",
    )
    if err != nil {
        log.Fatal("insert:", err)
    }
    rowsAffected, _ := result.RowsAffected()
    fmt.Printf("Rows affected: %d\n", rowsAffected)

    // Query a single row
    var id int
    var name, email string
    var createdAt time.Time
    err = db.QueryRowContext(ctx,
        "SELECT id, name, email, created_at FROM users WHERE email = $1",
        "alice@example.com",
    ).Scan(&id, &name, &email, &createdAt)
    if err != nil {
        if err == sql.ErrNoRows {
            fmt.Println("User not found")
        } else {
            log.Fatal("query row:", err)
        }
    } else {
        fmt.Printf("Found user %d: %s <%s> created at %v\n", id, name, email, createdAt)
    }

    // Query multiple rows
    rows, err := db.QueryContext(ctx,
        "SELECT id, name, email FROM users WHERE active = $1 ORDER BY name", true,
    )
    if err != nil {
        log.Fatal("query:", err)
    }
    defer rows.Close()

    fmt.Println("\nAll active users:")
    for rows.Next() {
        var uID int
        var uName, uEmail string
        if err := rows.Scan(&uID, &uName, &uEmail); err != nil {
            log.Fatal("scan:", err)
        }
        fmt.Printf("  [%d] %s <%s>\n", uID, uName, uEmail)
    }
    if err := rows.Err(); err != nil {
        log.Fatal("rows error:", err)
    }
}
```

## Summary

| Type | Purpose | Close needed? |
|------|---------|---------------|
| `*DB` | Connection pool | Yes, via `defer db.Close()` |
| `*Conn` | Single connection from pool | Yes, via `defer conn.Close()` |
| `*Tx` | Transaction | Must `Commit()` or `Rollback()` |
| `*Stmt` | Prepared statement | Yes, via `defer stmt.Close()` |
| `*Row` | Single row result | No |
| `*Rows` | Multiple row results | Yes, via `defer rows.Close()` |

The pattern is simple: open a pool with `sql.Open`, verify with `Ping`, use `ExecContext`/`QueryContext`/`QueryRowContext` for all operations, and always close resources you are responsible for.
