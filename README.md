# Go Database Mastery — Zero to Hero

A comprehensive, hands-on guide to mastering databases in Go — from absolute fundamentals to production-ready patterns.

---

## What You'll Learn

- How databases work internally (B-tree indexes, WAL, buffer pools, query planners)
- The relational model, SQL, and ACID properties
- PostgreSQL: connections, schema design, CRUD, JOINs, transactions, JSONB, dynamic queries
- MongoDB: document model, insert/find/update/delete, aggregation pipelines, change streams
- Redis: caching strategies, pub/sub, session management, data structures
- SQL injection and NoSQL injection prevention
- Input validation and secure query patterns
- GORM: ORM usage, associations, hooks, and when to avoid ORMs
- Repository pattern, migrations, testing database code
- Production patterns: connection pooling, health checks, graceful shutdown, observability

---

## Prerequisites

| Requirement | Minimum Version | Purpose |
|---|---|---|
| Go | 1.21+ | All examples use modern Go |
| PostgreSQL | 14+ | Relational database examples |
| MongoDB | 6.0+ | Document database examples |
| Redis | 7.0+ | Key-value store examples |
| Basic Go knowledge | — | Structs, interfaces, goroutines, error handling |

---

## How to Use This Guide

Follow this learning path for the best experience:

```
Step 1: Part 1 — Why Databases? (theory foundation)
   ↓
Step 2: Part 2 — Go Database Ecosystem (driver options)
   ↓
Step 3: Part 3 — PostgreSQL (relational fundamentals)
   ↓
Step 4: Part 4 — Security (SQL/NoSQL injection — learn BEFORE NoSQL)
   ↓
Step 5: Part 5 — MongoDB  ──┐
        Part 6 — Redis   ──┤ (can be done in parallel)
                           ↓
Step 6: Part 7 — GORM (ORM layer, after understanding raw SQL)
   ↓
Step 7: Part 8 — Advanced (migrations, testing, patterns, production)
   ↓
Reference: Part 9 — Comparison (SQL vs NoSQL decision guide)
```

> **Tip:** Part 1 is theory-heavy but essential. Don't skip it even if you think you know databases. The internal mechanics (B-trees, WAL, query planning) will change how you write queries.

---

## Project Structure

```
Go Database/
├── README.md                          ← You are here
├── part2-go-ecosystem/
├── part3-postgresql/
│   ├── 01-connect/
│   ├── 02-schema/
│   ├── 03-insert/
│   ├── 04-select/
│   ├── 05-update-delete/
│   ├── 06-joins/
│   ├── 07-aggregations/
│   ├── 08-transactions/
│   ├── 09-prepared-statements/
│   ├── 10-batch-operations/
│   ├── 11-jsonb/
│   └── 12-dynamic-queries/
├── part4-security/
│   ├── 01-sql-injection-attack/
│   ├── 02-sql-injection-fix/
│   ├── 03-nosql-injection-mongo/
│   ├── 04-nosql-injection-fix/
│   ├── 05-redis-injection/
│   └── 06-input-validation/
├── part5-mongodb/
│   ├── 01-connect/
│   ├── 02-insert/
│   ├── 03-find/
│   ├── 04-update/
│   ├── 05-delete/
│   ├── 06-indexes/
│   ├── 07-aggregation/
│   ├── 08-transactions/
│   └── 09-change-streams/
├── part6-redis/
│   ├── 01-connect/
│   ├── 02-basic-operations/
│   ├── 03-data-structures/
│   ├── 04-pipeline-transactions/
│   ├── 05-pubsub/
│   ├── 06-caching-patterns/
│   └── 07-session-management/
├── part7-gorm/
│   ├── 01-setup/
│   ├── 02-crud/
│   ├── 03-associations/
│   ├── 04-hooks/
│   ├── 05-transactions/
│   ├── 06-raw-sql/
│   └── 07-gorm-vs-raw/
├── part8-advanced/
│   ├── 01-migrations/
│   ├── 02-testing/
│   ├── 03-repository-pattern/
│   └── 04-production/
│       ├── graceful-shutdown/
│       ├── healthcheck/
│       └── logging/
└── part9-comparison/
```

---

# PART 1 — Why Databases? (Theory)

This section is for developers who have never used a database. By the end, you will understand what databases are, why they exist, how they work internally, and when to use which type.

---

## 1.1 What is Data?

**Data** is any piece of information your application needs to store and retrieve. It can be:

- **Raw data**: Unorganized bytes — a JPEG image, a stream of log lines, a binary blob.
- **Structured data**: Organized into a consistent format — a user record with name, email, and password hash.

### Raw data (unorganized)

```
john@example.com,John,30
jane@example.com,Jane,25
bob@invalid
john@example.com,Duplicate,99
```

This is just text in a file. Nothing stops you from adding malformed records, duplicates, or mixing unrelated data.

### Structured data (organized)

```json
[
  {
    "id": 1,
    "email": "john@example.com",
    "name": "John",
    "age": 30
  },
  {
    "id": 2,
    "email": "jane@example.com",
    "name": "Jane",
    "age": 25
  }
]
```

Even this JSON file has no guarantees. Nothing prevents duplicate emails, negative ages, or a sudden change in field names between records.

### Why organizing data matters

An application needs to:
1. **Find** a user by email (lookup)
2. **Update** a user's name (modification)
3. **Delete** a user who deactivated their account (removal)
4. **List** all users who signed up this month (filtering)
5. **Count** users by country (aggregation)
6. **Prevent** two users from having the same email (uniqueness)
7. **Keep** user orders consistent when a payment succeeds (integrity)

Without a database, every one of these operations requires you to build custom logic, handle edge cases, and hope nothing goes wrong.

---

## 1.2 File I/O vs Databases

Let's see the same task implemented two ways: storing and retrieving user data.

### Approach 1: File I/O (no database)

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func SaveUsers(filename string, users []User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

func LoadUsers(filename string) ([]User, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	return users, nil
}

func FindUserByEmail(filename, email string) (*User, error) {
	users, err := LoadUsers(filename)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if users[i].Email == email {
			return &users[i], nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func AddUser(filename string, newUser User) error {
	users, err := LoadUsers(filename)
	if err != nil {
		return err
	}
	for _, u := range users {
		if u.Email == newUser.Email {
			return fmt.Errorf("email already exists")
		}
	}
	users = append(users, newUser)
	return SaveUsers(filename, users)
}

func main() {
	file := "users.json"

	AddUser(file, User{ID: 1, Name: "Alice", Email: "alice@example.com"})
	AddUser(file, User{ID: 2, Name: "Bob", Email: "bob@example.com"})

	user, err := FindUserByEmail(file, "alice@example.com")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Found: %s (%s)\n", user.Name, user.Email)

	time.Sleep(1 * time.Second)
}
```

This works for a tiny script. Now let's see what breaks at scale.

### Problems with file-based storage

**1. No concurrent access safety**

If two goroutines call `AddUser` simultaneously, both read the file, both append, and the last writer wins — the first user's write is silently lost.

```go
// Goroutine A reads: [Alice]
// Goroutine B reads: [Alice]
// Goroutine A writes: [Alice, Bob]
// Goroutine B writes: [Alice, Charlie]  ← Bob is lost
```

You could add a mutex, but that only protects one process. Two separate programs (or two servers) accessing the same file have no coordination at all.

**2. No indexing — must scan entire file**

To find user `bob@example.com`, you must read and unmarshal the entire file, then loop through every record. If the file has 1 million users, you scan all 1 million every time. This is O(n).

**3. No relational integrity**

You can't enforce that every order references a valid user. Nothing stops you from creating an order for user ID 999 when only users 1 and 2 exist.

**4. Can't query efficiently**

There's no equivalent of `SELECT * FROM users WHERE age > 25 AND country = 'US'`. You'd have to deserialize every record and check each field manually.

**5. No ACID guarantees**

If your program crashes between `LoadUsers` and `SaveUsers`, the file may be partially written (corrupted JSON) or you may lose in-memory changes. There's no transaction boundary.

**6. No access control**

Anyone who can read the file sees all user data, including emails and passwords. There's no concept of "this service can only read, that service can write."

**7. File grows unbounded**

After deleting users, the file still contains their data until you rewrite it. There's no space reclamation. Over time, the file grows, and operations get slower.

### Approach 2: Database

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type User struct {
	ID    int
	Name  string
	Email string
}

func main() {
	ctx := context.Background()

	db, err := sql.Open("postgres", "postgres://localhost:5432/myapp?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal("database unreachable:", err)
	}

	// Create table (run once)
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id    SERIAL PRIMARY KEY,
			name  TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Insert — uniqueness enforced by UNIQUE constraint
	_, err = db.ExecContext(ctx,
		`INSERT INTO users (name, email) VALUES ($1, $2) ON CONFLICT (email) DO NOTHING`,
		"Alice", "alice@example.com",
	)
	if err != nil {
		log.Fatal(err)
	}

	// Query one user by email — uses index, O(log n)
	var user User
	err = db.QueryRowContext(ctx,
		`SELECT id, name, email FROM users WHERE email = $1`,
		"alice@example.com",
	).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found: %s (%s)\n", user.Name, user.Email)

	// Query with conditions
	rows, err := db.QueryContext(ctx,
		`SELECT id, name, email FROM users WHERE name LIKE $1 ORDER BY name`,
		"%A%",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email)
		fmt.Printf("  %s\n", u.Name)
	}
}
```

Every problem from the file approach is solved:

| File Problem | Database Solution |
|---|---|
| No concurrent access | Database handles thousands of simultaneous connections safely |
| No indexing | B-tree index on `email` makes lookups O(log n) |
| No relational integrity | Foreign keys, CHECK constraints, UNIQUE constraints |
| No efficient queries | SQL WHERE, ORDER BY, GROUP BY, JOIN |
| No ACID | Transactions guarantee consistency even on crashes |
| No access control | Roles and permissions: read-only users, admin users |
| Unbounded growth | Space reclamation, vacuuming, proper data types |

---

## 1.3 What is a Database / DBMS?

### Database

A **database** is an organized collection of structured data, stored and accessed electronically. Think of it as a filing system — but one that enforces rules about what goes in, how it's organized, and who can access it.

### DBMS (Database Management System)

A **DBMS** is the software that manages the database. It handles:
- Reading and writing data
- Enforcing rules (constraints)
- Handling concurrent access
- Backing up and recovering data
- Authenticating and authorizing users

When people say "database," they usually mean the DBMS.

### Client-Server Model

Most databases use a client-server architecture:

```
┌─────────────┐      TCP/IP       ┌─────────────────┐
│   Go App    │ ───────────────►  │  PostgreSQL      │
│  (Client)   │   port 5432       │  (Server)        │
└─────────────┘                   │                  │
                                  │  Manages data    │
┌─────────────┐      TCP/IP       │  Enforces rules  │
│  Another    │ ───────────────►  │  Handles locks   │
│  App        │   port 5432       │  Writes to disk  │
└─────────────┘                   └─────────────────┘
```

Your Go application connects to the database server over a network (or localhost). The database server manages the data, handles concurrency, and returns results.

### Common Databases

| Database | Type | Use Case |
|---|---|---|
| PostgreSQL | Relational (SQL) | Complex queries, data integrity, ACID |
| MySQL | Relational (SQL) | Web applications, read-heavy workloads |
| MongoDB | Document (NoSQL) | Flexible schemas, rapid prototyping |
| Redis | Key-Value (NoSQL) | Caching, sessions, real-time messaging |
| SQLite | Relational (embedded) | Local apps, testing, single-user |

---

## 1.4 Relational Model (SQL)

The relational model organizes data into **tables** with strict rules.

### Core Concepts

**Table**: A collection of related data. Think of it as a spreadsheet with headers.

**Row (Record)**: One entry in the table. Like a single row in a spreadsheet.

**Column (Field)**: A specific attribute. Each column has a data type (INTEGER, TEXT, BOOLEAN, TIMESTAMP).

**Primary Key**: A column (or set of columns) that uniquely identifies each row. No two rows can have the same primary key, and it can never be NULL.

**Foreign Key**: A column in one table that references the primary key of another table. This creates a relationship between the two tables.

### Example: Users, Posts, and Comments

Consider a blog. You need to store:
- Users who write posts
- Posts written by users
- Comments on posts

#### Users Table

| id (PK) | name | email | created_at |
|---|---|---|---|
| 1 | Alice | alice@example.com | 2025-01-15 |
| 2 | Bob | bob@example.com | 2025-02-20 |

#### Posts Table

| id (PK) | user_id (FK → users.id) | title | body | created_at |
|---|---|---|---|---|
| 101 | 1 | Hello World | My first post... | 2025-03-01 |
| 102 | 1 | Go Databases | Learning SQL... | 2025-03-15 |
| 103 | 2 | Redis Basics | Caching with... | 2025-03-20 |

#### Comments Table

| id (PK) | post_id (FK → posts.id) | user_id (FK → users.id) | body | created_at |
|---|---|---|---|---|
| 1001 | 101 | 2 | Great post! | 2025-03-02 |
| 1002 | 101 | 1 | Thanks Bob! | 2025-03-02 |
| 1003 | 103 | 1 | Nice overview | 2025-03-21 |

### Relationships

```
┌─────────────┐
│    users     │
├─────────────┤
│ id (PK)     │──── 1:N ────┐
│ name        │              │
│ email       │              │
│ created_at  │              │
└─────────────┘              │
                             ▼
                    ┌──────────────┐
                    │    posts      │
                    ├──────────────┤
                    │ id (PK)      │──── 1:N ────┐
                    │ user_id (FK) │              │
                    │ title        │              │
                    │ body         │              │
                    │ created_at   │              │
                    └──────────────┘              │
                                                  ▼
                                        ┌──────────────┐
                                        │   comments    │
                                        ├──────────────┤
                                        │ id (PK)      │
                                        │ post_id (FK) │
                                        │ user_id (FK) │
                                        │ body         │
                                        │ created_at   │
                                        └──────────────┘
```

**One-to-One**: One user has one profile. (Not shown above, but common.)

**One-to-Many**: One user has many posts. One post has many comments. The foreign key lives on the "many" side.

**Many-to-Many**: Many users can tag many posts. Requires a junction table:

```
┌─────────┐       ┌────────────┐       ┌─────────┐
│  users   │       │  post_tags  │       │  tags    │
├─────────┤       ├────────────┤       ├─────────┤
│ id (PK) │──1:N──│ user_id(FK)│       │ id (PK) │
│ name    │       │ tag_id (FK)│──N:1──│ name    │
└─────────┘       └────────────┘       └─────────┘
```

### SQL to create these tables

```sql
CREATE TABLE users (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    email      TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE posts (
    id         SERIAL PRIMARY KEY,
    user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE comments (
    id         SERIAL PRIMARY KEY,
    post_id    INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE tags (
    id   SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

CREATE TABLE post_tags (
    post_id INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id  INT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);
```

The `REFERENCES` keyword creates a foreign key. `ON DELETE CASCADE` means if a post is deleted, its comments are also deleted automatically.

---

## 1.5 ACID Properties

ACID stands for **Atomicity, Consistency, Isolation, Durability**. These properties guarantee that database transactions are processed reliably, even in the event of power failures, errors, or concurrency.

### Atomicity — All or Nothing

A transaction is a group of operations that must all succeed or all fail. There is no partial completion.

**Analogy: Bank transfer**

Alice sends $100 to Bob. This requires two operations:
1. Debit $100 from Alice's account
2. Credit $100 to Bob's account

If the system crashes after step 1 but before step 2, $100 disappears. Atomicity ensures both happen or neither does.

```sql
BEGIN;
  UPDATE accounts SET balance = balance - 100 WHERE user_id = 1;
  UPDATE accounts SET balance = balance + 100 WHERE user_id = 2;
COMMIT;
```

If any statement fails, the entire transaction is rolled back:

```sql
BEGIN;
  UPDATE accounts SET balance = balance - 100 WHERE user_id = 1;
  -- This fails (insufficient funds)
  UPDATE accounts SET balance = balance + 999999 WHERE user_id = 2;
ROLLBACK;  -- Alice's debit is also undone
```

### Consistency — Valid States Only

Every transaction moves the database from one valid state to another. Constraints are always enforced.

- A `UNIQUE` column never has duplicates — a transaction that would create one is rejected.
- A `FOREIGN KEY` never references a non-existent row.
- A `CHECK` constraint (e.g., `age >= 0`) is always satisfied.
- If a constraint is violated, the transaction is rolled back, and the database remains in its previous valid state.

```sql
-- This fails because the email already exists
INSERT INTO users (name, email) VALUES ('Eve', 'alice@example.com');
-- ERROR: duplicate key value violates unique constraint "users_email_key"
-- The database remains unchanged.
```

### Isolation — Concurrent Transactions Don't Interfere

When multiple transactions run simultaneously, they shouldn't see each other's intermediate states. Isolation ensures each transaction feels like it's the only one running.

**Isolation Levels** (from weakest to strongest):

| Level | Dirty Read | Non-Repeatable Read | Phantom Read |
|---|---|---|---|
| Read Uncommitted | Possible | Possible | Possible |
| Read Committed | No | Possible | Possible |
| Repeatable Read | No | No | Possible |
| Serializable | No | No | No |

- **Dirty Read**: Transaction B reads data that Transaction A has written but not yet committed. If A rolls back, B has read data that never existed.
- **Non-Repeatable Read**: Transaction B reads the same row twice and gets different values because Transaction A modified it between reads.
- **Phantom Read**: Transaction B queries for rows matching a condition, gets 3 results. Transaction A inserts a new row matching that condition. B queries again and gets 4 results — a "phantom" row appeared.

PostgreSQL defaults to **Read Committed**, which prevents dirty reads. For stronger guarantees, use `SET TRANSACTION ISOLATION LEVEL SERIALIZABLE`.

```sql
-- Transaction A
BEGIN ISOLATION LEVEL SERIALIZABLE;
SELECT balance FROM accounts WHERE user_id = 1;  -- sees $500
-- ... some time passes ...
SELECT balance FROM accounts WHERE user_id = 1;  -- still $500 (guaranteed)
COMMIT;

-- Transaction B (running concurrently)
BEGIN ISOLATION LEVEL SERIALIZABLE;
UPDATE accounts SET balance = balance + 100 WHERE user_id = 1;
COMMIT;  -- If this conflicts with A, one transaction is rolled back
```

### Durability — Committed Data Survives Crashes

Once a transaction is committed, the data is permanent — even if the server crashes immediately after. The database writes changes to disk before confirming the commit.

PostgreSQL uses **Write-Ahead Logging (WAL)** for durability. Changes are written to a log file before being applied to the actual data files. On restart, the database replays the WAL to recover committed changes.

```sql
-- After this COMMIT returns successfully, the data is on disk.
-- Even if the power goes out right now, Alice's $100 debit is preserved.
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE user_id = 1;
COMMIT;  -- ← data is durable after this point
-- *server crashes here*  ← data is safe
```

---

## 1.6 SQL vs NoSQL — Complete Comparison

| Feature | SQL (PostgreSQL) | Document (MongoDB) | Key-Value (Redis) |
|---|---|---|---|
| **Schema** | Fixed schema — define columns and types upfront | Flexible schema — each document can have different fields | No schema — just key-value pairs |
| **Query Language** | SQL (structured, declarative) | MongoDB Query API (JSON-based) | Commands (GET, SET, HGET, etc.) |
| **Relationships** | Native JOINs across tables | Embedded documents or `$lookup` (slow) | None — denormalize everything |
| **Scaling** | Vertical (bigger CPU/RAM) | Horizontal (sharding across servers) | Horizontal (Redis Cluster) |
| **ACID** | Full ACID across all operations | Multi-document transactions (since v4.0) | Single-command atomic (MULTI/EXEC for multi) |
| **Data Model** | Normalized tables | Nested documents (BSON) | Flat key-value or simple structures |
| **Best For** | Complex queries, data integrity, financial data | Flexible documents, rapid prototyping, content management | Caching, session storage, real-time leaderboards, pub/sub |
| **Worst For** | Highly dynamic schemas, rapid iteration | Complex multi-table joins | Complex queries, relationships, large datasets |
| **Example** | Banking, ERP, inventory management | Blog posts, product catalogs, user profiles | Rate limiting, caching, message queues |
| **Go Driver** | `database/sql` + `lib/pq` | `go.mongodb.org/mongo-driver` | `github.com/redis/go-redis` |

### When to Use What

**Choose PostgreSQL when:**
- Data integrity is critical (financial, medical, legal)
- You need complex queries with JOINs, subqueries, aggregations
- Your data model is stable and well-defined
- You need ACID transactions across multiple tables

**Choose MongoDB when:**
- Your data structure varies between records
- You need to iterate quickly on schema design
- Your data naturally fits into documents (nested objects)
- You're building content management, catalogs, or event logs

**Choose Redis when:**
- You need sub-millisecond reads for caching
- You're implementing sessions, rate limiting, or leaderboards
- You need pub/sub messaging between services
- Your data is simple (strings, lists, sets, hashes)

**Use both (Polyglot Persistence):**
- PostgreSQL for core business data + Redis for caching
- PostgreSQL for transactions + MongoDB for logs/events
- This is the most common pattern in production systems

---

## 1.7 Behind the Scenes — How Databases Work

Understanding these internals will make you dramatically better at writing queries and designing schemas.

### B-Tree Indexes

A **B-tree** is a self-balancing tree data structure that keeps data sorted and allows searches, sequential access, insertions, and deletions in O(log n) time.

**Analogy: Book index**

Imagine a 1000-page cookbook. At the back, there's an index:
- "Banana bread .............. page 45"
- "Chocolate cake ............ page 112"
- "Sourdough ................. page 203"

To find the sourdough recipe, you don't read pages 1–202. You flip to the index, find "Sourdough" alphabetically, and jump to page 203.

A B-tree index works the same way for database data:

```
                    ┌──────────────────┐
                    │   [50 | 100]     │  ← Root node (top of tree)
                    └────────┬─────────┘
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
     ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
     │ [10 | 25]   │ │ [60 | 75]   │ │ [110 | 150] │  ← Internal nodes
     └──────┬──────┘ └──────┬──────┘ └──────┬──────┘
        ┌───┴───┐       ┌───┴───┐       ┌───┴───┐
        ▼       ▼       ▼       ▼       ▼       ▼
     ┌─────┐┌─────┐┌─────┐┌─────┐┌─────┐┌─────┐
     │1-9  ││11-24││26-49││51-59││61-74││...  │  ← Leaf nodes (actual data)
     └─────┘└─────┘└─────┘└─────┘└─────┘└─────┘
```

To find the row with `id = 73`:
1. Start at root: 73 > 50, go right → 73 < 100, go middle
2. At node [60 | 75]: 73 > 60, go right → 73 < 75, go left
3. At leaf [61-74]: found! O(log n) steps instead of scanning all rows.

**Without an index** (full table scan): Read every row until you find 73. O(n).
**With a B-tree index**: Follow the tree. O(log n). For 1 million rows, that's ~20 steps vs 1,000,000.

### Write-Ahead Logging (WAL)

WAL ensures **durability** — committed data survives crashes.

```
Normal operation:
┌──────────────────────────────────────────────────┐
│                                                  │
│  1. Transaction writes changes to WAL (log file) │
│                        ▼                          │
│  2. WAL is flushed to disk (fsync)               │
│                        ▼                          │
│  3. Commit is acknowledged to client              │
│                        ▼                          │
│  4. Later: changes applied to actual data files   │
│                                                  │
└──────────────────────────────────────────────────┘

Crash recovery:
┌──────────────────────────────────────────────────┐
│                                                  │
│  1. Database starts up                            │
│  2. Reads WAL file                               │
│  3. Finds committed transactions not yet on disk  │
│  4. Replays those changes                         │
│  5. Database is consistent                        │
│                                                  │
└──────────────────────────────────────────────────┘
```

Why write to a log first instead of directly to the data files?

- **Data files** are large and scattered across disk. Writing to them is slow and requires random I/O.
- **WAL** is a single append-only file. Sequential writes are much faster.
- If the server crashes mid-write, the WAL has the complete change, but the data file may be partially written. On recovery, the WAL is replayed to fix the data file.

### Buffer Pool

The **buffer pool** is a region of memory where frequently accessed data pages are cached.

```
┌─────────────┐     ┌──────────────────┐     ┌──────────────┐
│   Go App    │────►│   Buffer Pool    │────►│   Disk       │
│  (queries)  │     │   (RAM cache)    │     │  (data files)│
└─────────────┘     └──────────────────┘     └──────────────┘
                           │
                    Cache hit → fast (µs)
                    Cache miss → slow (ms), read from disk
```

- When a query reads a row, the database first checks the buffer pool.
- If the page is in memory (cache hit), it returns immediately (~microseconds).
- If not (cache miss), it reads from disk (~milliseconds), caches the page, then returns.
- PostgreSQL calls this the **shared buffers** (configured via `shared_buffers` in `postgresql.conf`).

### Query Planner

When you run a SQL query, PostgreSQL doesn't just execute it naively. It has a **query planner** (also called query optimizer) that figures out the best way to execute it.

```
Your SQL Query
      │
      ▼
┌─────────────┐
│   Parser    │  → Validates syntax, resolves table/column names
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Planner   │  → Generates multiple execution plans
└──────┬──────┘     → Estimates cost of each plan
       │            → Chooses lowest-cost plan
       ▼
┌─────────────┐
│  Executor   │  → Executes the chosen plan
└──────┬──────┘     → Reads from buffer pool / disk
       │            → Returns rows to client
       ▼
    Results
```

You can see the planner's decision with `EXPLAIN ANALYZE`:

```sql
EXPLAIN ANALYZE
SELECT * FROM posts WHERE user_id = 42;

-- Output:
-- Index Scan using posts_user_id_idx on posts  (cost=0.29..8.31 rows=5 width=...)
--   Index Cond: (user_id = 42)
--   Planning Time: 0.150 ms
--   Execution Time: 0.080 ms
```

This tells you the planner chose an index scan (fast) instead of a sequential scan (slow).

### How a SELECT Works Step by Step

```sql
SELECT u.name, COUNT(c.id) AS comment_count
FROM users u
JOIN posts p ON p.user_id = u.id
JOIN comments c ON c.post_id = p.id
WHERE u.created_at > '2025-01-01'
GROUP BY u.name
ORDER BY comment_count DESC
LIMIT 10;
```

Step by step:

1. **Parse**: The SQL parser checks syntax and resolves `users` → table, `u.name` → column.
2. **Plan**: The query planner generates options:
   - Option A: Start with `users`, filter by `created_at`, then nested loop JOIN to `posts`, then to `comments`.
   - Option B: Hash join `posts` and `comments` first, then join to `users`.
   - The planner estimates costs and picks Option A (or B).
3. **Execute**: The executor runs the chosen plan:
   - Scans `users` (using index on `created_at` if available).
   - For each matching user, looks up their posts (using `posts_user_id_idx`).
   - For each post, looks up comments (using `comments_post_id_idx`).
4. **Aggregate**: Groups by `u.name`, counts comments per user.
5. **Sort**: Orders by `comment_count DESC`.
6. **Limit**: Takes only the first 10 rows.
7. **Return**: Sends results to the Go application.

---

## 1.8 Indexing Deep Dive

### What Are Indexes?

An index is a data structure that improves the speed of data retrieval operations at the cost of additional storage and slower writes.

**Analogy: Back of a textbook**

Without an index, finding a topic means reading every page. With an index, you look up the topic alphabetically and jump to the right page.

### Types of Indexes

#### B-Tree Index (default in PostgreSQL)

The most common index type. Good for equality and range queries.

```sql
-- Create a B-tree index on the email column
CREATE INDEX idx_users_email ON users (email);

-- Now this query is fast:
SELECT * FROM users WHERE email = 'alice@example.com';
-- Uses index: O(log n) instead of O(n)
```

Good for:
- `WHERE column = value`
- `WHERE column > value` (range)
- `WHERE column BETWEEN a AND b`
- `ORDER BY column`
- `JOIN ON column`

#### Hash Index

Only for exact-match equality. O(1) lookup. Cannot do range queries.

```sql
-- Hash index (PostgreSQL-specific syntax)
CREATE INDEX idx_users_email_hash ON users USING HASH (email);

-- This is fast:
SELECT * FROM users WHERE email = 'alice@example.com';

-- This CANNOT use the hash index:
SELECT * FROM users WHERE email > 'alice@example.com';
```

Hash indexes are rarely used in PostgreSQL because B-tree is almost as fast for equality and also supports ranges.

#### Composite Index (Multi-Column)

An index on multiple columns. **Order matters.**

```sql
-- Composite index on (country, age)
CREATE INDEX idx_users_country_age ON users (country, age);

-- This query uses the index efficiently:
SELECT * FROM users WHERE country = 'US' AND age > 25;
-- PostgreSQL can use both columns.

-- This query uses only the first column:
SELECT * FROM users WHERE country = 'US';
-- Still uses the index (on country only).

-- This query CANNOT use the composite index efficiently:
SELECT * FROM users WHERE age > 25;
-- The index starts with country, not age. PostgreSQL must scan all rows.
```

**Rule**: Put the most selective column (the one that filters out the most rows) first. Or put the column used in equality checks before columns used in range checks.

#### Partial Index

Index only a subset of rows. Saves space and speeds up writes.

```sql
-- Only index active users
CREATE INDEX idx_active_users ON users (email) WHERE is_active = true;

-- This query uses the partial index:
SELECT * FROM users WHERE email = 'alice@example.com' AND is_active = true;

-- This query does NOT use it:
SELECT * FROM users WHERE email = 'alice@example.com';
-- (because we didn't specify is_active = true)
```

Partial indexes are powerful when you frequently query a subset of data (e.g., active users, unprocessed orders).

#### Unique Index

Enforces uniqueness at the database level.

```sql
-- Two ways to create a unique index:
CREATE UNIQUE INDEX idx_users_email_unique ON users (email);
-- or
ALTER TABLE users ADD CONSTRAINT users_email_unique UNIQUE (email);

-- Both prevent:
INSERT INTO users (name, email) VALUES ('Eve', 'alice@example.com');
-- ERROR: duplicate key value violates unique constraint
```

### When Indexes HURT

Every index must be updated on every `INSERT`, `UPDATE`, and `DELETE`. If a table has 5 indexes, each write updates 5 B-trees.

**Write-heavy tables**: If a table is mostly written to (rarely queried), indexes add overhead without much benefit.

**Over-indexing**: Too many indexes slow down writes. A table with 15 indexes will have significantly slower INSERTs than one with 3.

**Unused indexes**: Indexes that are never used by queries waste space and slow down writes. Find them with:

```sql
SELECT
    schemaname,
    tablename,
    indexname,
    pg_size_pretty(pg_relation_size(indexrelid)) AS index_size
FROM pg_stat_user_indexes
WHERE idx_scan = 0
ORDER BY pg_relation_size(indexrelid) DESC;
```

### Using EXPLAIN ANALYZE

Always verify your queries use indexes:

```sql
-- Without index (sequential scan — slow on large tables)
EXPLAIN ANALYZE
SELECT * FROM users WHERE email = 'alice@example.com';

-- Output:
-- Seq Scan on users  (cost=0.00..1520.00 rows=1 width=...)
--   Filter: (email = 'alice@example.com')
--   Rows Removed by Filter: 999999
--   Planning Time: 0.100 ms
--   Execution Time: 45.230 ms  ← slow!

-- After creating index:
CREATE INDEX idx_users_email ON users (email);

EXPLAIN ANALYZE
SELECT * FROM users WHERE email = 'alice@example.com';

-- Output:
-- Index Scan using idx_users_email on users  (cost=0.42..8.44 rows=1 width=...)
--   Index Cond: (email = 'alice@example.com')
--   Planning Time: 0.150 ms
--   Execution Time: 0.080 ms  ← fast!
```

**Key EXPLAIN ANALYZE terms**:
- `Seq Scan` — reading every row (bad for large tables)
- `Index Scan` — using an index (good)
- `Index Only Scan` — all data is in the index, no table lookup needed (best)
- `Bitmap Index Scan` — using multiple indexes simultaneously
- `cost=0.00..1520.00` — estimated startup cost..total cost (lower is better)
- `rows=1` — estimated number of rows returned
- `actual time=` — real execution time

---

## Parts 2–9

### [Part 2 — Go Database Ecosystem](part2-go-ecosystem/)
Overview of database drivers, connection libraries, and the Go `database/sql` package.

### [Part 3 — PostgreSQL](part3-postgresql/)
Hands-on PostgreSQL with Go: connecting, schema design, CRUD, JOINs, aggregations, transactions, prepared statements, batch operations, JSONB, and dynamic queries.

### [Part 4 — Security](part4-security/)
SQL injection attacks and fixes, NoSQL injection in MongoDB, Redis injection, input validation, and secure query patterns.

### [Part 5 — MongoDB](part5-mongodb/)
Document database fundamentals: connecting, CRUD operations, indexing, aggregation pipelines, and change streams with Go.

### [Part 6 — Redis](part6-redis/)
Key-value store operations: basic commands, data structures, pipeline transactions, pub/sub messaging, caching patterns, and session management.

### [Part 7 — GORM](part7-gorm/)
The Go ORM: setup, CRUD, associations, hooks, transactions, raw SQL fallback, and when to use GORM vs raw SQL.

### [Part 8 — Advanced](part8-advanced/)
Production-ready patterns: database migrations, testing database code, repository pattern, connection pooling, health checks, logging, and graceful shutdown.

### [Part 9 — Comparison](part9-comparison/)
SQL vs NoSQL decision guide: when to use PostgreSQL, MongoDB, Redis, or a combination.

---

## License

This project is licensed under the **MIT License**.

```
MIT License

Copyright (c) 2025

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
