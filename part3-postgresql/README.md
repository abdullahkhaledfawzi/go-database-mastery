# PostgreSQL with Go — Complete Guide

A hands-on guide to working with PostgreSQL in Go using **pgx/v5**, covering raw SQL patterns from basic connections to advanced dynamic queries.

## Prerequisites

- **Go 1.21+**
- **PostgreSQL 14+** running locally or in Docker

## Setup

```bash
# 1. Start PostgreSQL (Docker example)
docker run --name go-postgres -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres:16

# 2. Create the database and seed data
psql -U postgres -h localhost -f setup.sql

# 3. Install dependencies
go mod tidy
```

Each section is a standalone program you can run:

```bash
cd 01-connect && go run main.go
```

## Sections

| # | Folder | Topic |
|---|--------|-------|
| 01 | `01-connect` | Connecting to PostgreSQL with pgxpool |
| 02 | `02-schema` | Creating tables, data types, constraints |
| 03 | `03-insert` | INSERT patterns, RETURNING, batch inserts, COPY |
| 04 | `04-select` | Querying rows, scanning structs, NULL handling |
| 05 | `05-update-delete` | UPDATE/DELETE with RETURNING, rows affected, soft delete |
| 06 | `06-joins` | INNER JOIN, LEFT JOIN, multi-table queries |
| 07 | `07-aggregations` | COUNT, SUM, AVG, GROUP BY, HAVING |
| 08 | `08-transactions` | BEGIN/COMMIT/ROLLBACK, savepoints, account transfers |
| 09 | `09-prepared-statements` | Prepare/Execute for repeated queries |
| 10 | `10-batch-operations` | pgx batch API and COPY for bulk loading |
| 11 | `11-jsonb` | Storing/querying JSONB, GIN indexes |
| 12 | `12-dynamic-queries` | Dynamic WHERE clauses, allowlisted ORDER BY |

## Connection Pattern

Every example uses the same connection setup:

```go
connString := "postgres://postgres:secret@localhost:5432/go_db?sslmode=disable"
pool, err := pgxpool.New(ctx, connString)
if err != nil { ... }
defer pool.Close()
```

Set `DATABASE_URL` environment variable to override the default.

## Key Concepts

- **pgxpool** — Connection pool built into pgx (no separate driver needed)
- **$1, $2, $3** — PostgreSQL parameter placeholders (positional, not `?`)
- **RETURNING** — Get inserted/updated/deleted rows in one round trip
- **JSONB** — Binary JSON with indexing and operators (`->`, `->>`, `@>`)
- **COPY** — Bulk data loading at wire-protocol speed
- **Batch** — Send multiple queries in a single round trip
