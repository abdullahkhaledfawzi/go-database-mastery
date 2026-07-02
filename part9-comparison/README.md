# PostgreSQL vs MongoDB vs Redis — When to Use What

## Quick Decision Matrix

| Feature | PostgreSQL | MongoDB | Redis |
|---|---|---|---|
| **Type** | Relational (SQL) | Document (NoSQL) | Key-Value (NoSQL) |
| **Data Model** | Tables with rows/columns | Collections of documents | Keys mapped to values |
| **Schema** | Fixed schema (migrations) | Flexible schema | No schema |
| **Query Language** | SQL | MongoDB Query API | Redis Commands |
| **Relationships** | Native JOINs | Embedded docs or $lookup | None |
| **ACID** | Full ACID | Multi-document transactions (replica set) | Single-command atomic |
| **Scaling** | Vertical (bigger server) | Horizontal (sharding) | Horizontal (Cluster) |
| **Performance** | Excellent for complex queries | Excellent for document reads | Microsecond latency (in-memory) |
| **Persistence** | Disk (WAL) | Disk (journal) | Optional (RDB/AOF) |
| **Go Driver** | pgx/v5 (mature, fast) | mongo-go-driver (official) | go-redis/v9 (mature) |
| **Go ORM** | GORM, sqlx | No popular ORM needed | N/A |
| **Best For** | Complex queries, data integrity, reporting | Flexible schemas, nested data, rapid prototyping | Caching, sessions, queues, leaderboards, pub/sub |

## Use Case Guide

### Use PostgreSQL When:
- Data has clear relationships (users → posts → comments)
- You need complex queries (JOINs, aggregations, subqueries)
- Data integrity is critical (financial data, user accounts)
- You need ACID transactions across multiple tables
- You need full-text search (built-in tsvector/tsquery)
- You need JSONB for semi-structured data WITH querying
- You need row-level security
- You want mature tooling and ecosystem

### Use MongoDB When:
- Schema changes frequently or is unknown upfront
- Data is naturally hierarchical/nested (product catalogs, content management)
- You need horizontal scaling from day one
- Rapid prototyping where schema flexibility matters
- Documents are self-contained (no need for JOINs)
- You're storing varied data types (IoT data, user profiles with different fields)
- Read/write patterns are simple (get/set entire documents)

### Use Redis When:
- You need microsecond response times (caching, sessions)
- Data is naturally key-value (user sessions, API tokens)
- You need pub/sub messaging
- You need rate limiting
- You need real-time leaderboards (sorted sets)
- You need job queues (lists)
- You need counting (INCR)
- Data can be lost without critical consequences (cache)

## Common Patterns: Combining Databases

Many production systems use multiple databases together:

### PostgreSQL + Redis (Most Common)
- PostgreSQL: primary data store (users, orders, products)
- Redis: caching layer (session data, frequently accessed queries)
- Pattern: Check Redis cache → miss → query PostgreSQL → store result in Redis

### PostgreSQL + MongoDB
- PostgreSQL: transactional data (users, payments, orders)
- MongoDB: content/document storage (blog posts, product descriptions, search indices)

### MongoDB + Redis
- MongoDB: primary document store
- Redis: caching + real-time features (pub/sub, leaderboards)

## Go Ecosystem Comparison

| Concern | PostgreSQL (pgx) | MongoDB (mongo-go-driver) | Redis (go-redis) |
|---|---|---|---|
| Connection pooling | Built-in (pgxpool) | Built-in | Built-in |
| Context support | Full | Full | Full |
| Transactions | Full support | Multi-doc (replica set) | MULTI/EXEC |
| Prepared statements | Yes | No (uses command protocol) | No |
| Streaming/cursors | Yes | Yes (cursor iteration) | Yes (Scan) |
| Migrations | golang-migrate | Mongock, custom | N/A |
| Testing | testcontainers-go | testcontainers-go | miniredis (in-memory) |
| Logging | pgx built-in logging | Custom logger option | Custom logger option |

## Migration Paths

| From | To | Difficulty | Notes |
|---|---|---|---|
| SQLite → PostgreSQL | Easy | Similar SQL, just add features |
| MySQL → PostgreSQL | Easy | Mostly compatible, some syntax differences |
| PostgreSQL → MongoDB | Hard | Redesign data model, lose JOINs |
| Any SQL → Redis | N/A | Usually added as cache layer, not replacement |
| MongoDB → PostgreSQL | Hard | Design schema, normalize data |
| GORM → pgx raw SQL | Medium | Rewrite queries, keep models |

## Performance Benchmarks (Approximate)

| Operation | PostgreSQL | MongoDB | Redis |
|---|---|---|---|
| Single read (by ID) | ~1-5ms | ~1-3ms | ~0.1-0.5ms |
| Complex query (JOIN) | ~5-50ms | ~10-100ms (if $lookup) | N/A |
| Bulk insert (1000 rows) | ~50-200ms | ~30-100ms | ~10-50ms (pipeline) |
| Concurrent reads (1000/sec) | Good (with pooling) | Good (with replica set) | Excellent |

Note: These are rough estimates. Real performance depends on data size, indexes, hardware, and query patterns.

## Final Recommendation

**For most Go applications starting out:**
1. Use **PostgreSQL** as your primary database (it can handle almost everything)
2. Add **Redis** when you need caching or real-time features
3. Consider **MongoDB** only if your data is truly document-oriented and schema-flexibility is critical

**The best database is the one that fits your use case.** Don't choose MongoDB because it's "new" — PostgreSQL with JSONB gives you document storage WITH relational querying. Don't choose Redis for persistent data — it's designed for ephemeral, fast-access data.

---

*Part of [Go Database Mastery](../README.md)*
