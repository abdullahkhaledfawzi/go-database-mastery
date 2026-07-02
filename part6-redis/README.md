# Redis with Go — Key-Value Store Guide

Redis is an open-source, in-memory data structure store used as a database, cache, message broker, and streaming engine. It delivers sub-millisecond response times, supports rich data types, and is a staple in modern backend architectures for caching, session management, real-time analytics, and pub/sub messaging.

This guide walks you through using Redis from Go with the official `go-redis/v9` library.

## Sections

| # | Section | What You'll Learn |
|---|---------|-------------------|
| 01 | Connect | Client creation, connection options, health checks |
| 02 | Basic Operations | Get/Set/Del, TTL, counters, atomic ops |
| 03 | Data Structures | Strings, Lists, Sets, Sorted Sets, Hashes |
| 04 | Pipeline & Transactions | Batch commands, MULTI/EXEC, performance |
| 05 | Pub/Sub | Channels, pattern subscriptions, notifications |
| 06 | Caching Patterns | Cache-aside, write-through, invalidation, stampede protection |
| 07 | Session Management | Create, read, refresh, delete sessions |

## Setup

### 1. Install Redis

```bash
# Ubuntu/Debian
sudo apt install redis-server

# macOS
brew install redis

# Windows — use Docker
docker run -d -p 6379:6379 redis:7-alpine

# Verify
redis-cli ping
# Expected: PONG
```

### 2. Install Go dependencies

```bash
cd part6-redis
go mod tidy
```

### 3. Run any example

```bash
go run ./01-connect
```

> **Note:** All examples assume Redis is running on `localhost:6379` with no password.
