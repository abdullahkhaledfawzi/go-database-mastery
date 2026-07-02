# Database Security — Vulnerabilities & Prevention

Security is not optional — it is a fundamental requirement for every application that handles data. Database vulnerabilities are among the most exploited attack vectors in software, and a single mistake can lead to data breaches, unauthorized access, or complete system compromise.

This module covers the most critical database security topics every Go developer must understand.

## ⚠️ EDUCATIONAL PURPOSE ONLY

> **The injection examples in this guide are for LEARNING purposes only.**
> Never use SQL/NoSQL injection techniques in production or against systems you do not own.
> Understanding how attacks work is the first step to building secure applications.

## Sections

| # | Topic | Description |
|---|-------|-------------|
| 01 | SQL Injection Attack | How attackers exploit string-concatenated queries (VULNERABLE code) |
| 02 | SQL Injection Fix | Parameterized queries, prepared statements, and safe patterns |
| 03 | NoSQL Injection — MongoDB | How MongoDB operator injection bypasses authentication |
| 04 | NoSQL Injection Fix | Type assertions, input validation, and struct-based queries |
| 05 | Redis Injection | Command injection and Lua script vulnerabilities |
| 06 | Input Validation | Defense-in-depth: length, character, email, and SQL-safe validation |

## Key Takeaways

1. **Never concatenate user input into queries** — always use parameterized queries
2. **Validate and sanitize all input** — before it reaches any database
3. **Apply defense in depth** — don't rely on a single layer of protection
4. **Use allowlists over denylists** — whitelist what is allowed, reject everything else
5. **Keep dependencies updated** — known vulnerabilities are constantly discovered
6. **Log and monitor** — detect suspicious query patterns early

## Running the Examples

Each section is a standalone Go program:

```bash
# Navigate to any section
cd 01-sql-injection-attack
go run main.go

# For MongoDB examples, ensure MongoDB is running on localhost:27017
# For Redis examples, ensure Redis is running on localhost:6379
# For PostgreSQL examples, set DATABASE_URL environment variable
```

## Prerequisites

- Go 1.21+
- PostgreSQL (for SQL injection examples)
- MongoDB (for NoSQL injection examples)
- Redis (for Redis injection examples)

> **Never store these database services exposed to the internet without proper authentication and network security.**
