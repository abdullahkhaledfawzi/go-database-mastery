# GORM — Go ORM Guide

GORM is a feature-rich ORM library for Go that maps Go structs to database tables. It abstracts away raw SQL, letting you work with Go types directly while still supporting raw SQL when needed.

## Why an ORM?

**Pros**: Type safety, less boilerplate, built-in migrations, relationship handling, cross-database compatibility.

**Cons**: Abstraction overhead, N+1 query risk, harder to optimize, limited control over generated SQL.

**When to use GORM**: Rapid prototyping, standard CRUD apps, when team productivity matters more than microsecond performance.

**When to use raw SQL**: Complex queries, bulk operations, performance-critical paths, database-specific features.

## Sections

| # | Topic | Directory |
|---|-------|-----------|
| 1 | Setup & Models | `01-setup/` |
| 2 | CRUD Operations | `02-crud/` |
| 3 | Associations & Relations | `03-associations/` |
| 4 | Hooks & Lifecycle | `04-hooks/` |
| 5 | Transactions | `05-transactions/` |
| 6 | Raw SQL in GORM | `06-raw-sql/` |
| 7 | GORM vs Raw SQL | `07-gorm-vs-raw/` |

## Setup

```bash
# Get dependencies
go get gorm.io/gorm
go get gorm.io/driver/postgres

# Run any section
cd 01-setup && go run main.go
```

## Prerequisites

- Go 1.21+
- PostgreSQL running on localhost:5432
- Database `gorm_demo` created
- Connection string: `host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable`

Adjust the `dsn` in each file to match your local PostgreSQL credentials.
