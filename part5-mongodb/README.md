# MongoDB with Go — Document Database Guide

MongoDB is a document-oriented NoSQL database that stores data in flexible, JSON-like BSON (Binary JSON) documents. Unlike relational databases, MongoDB allows fields to vary between documents and supports rich, nested data structures. This makes it ideal for applications with evolving schemas, rapid prototyping, and complex hierarchical data.

## Sections

1. **01-connect** — Connect to MongoDB with the official `mongo-go-driver`
2. **02-insert** — Insert documents with `InsertOne` and `InsertMany`
3. **03-find** — Query documents with `FindOne`, `Find`, filters, and projections
4. **04-update** — Modify documents with update operators and upserts
5. **05-delete** — Remove documents with `DeleteOne` and `DeleteMany`
6. **06-indexes** — Create and manage indexes for performance optimization
7. **07-aggregation** — Process data with aggregation pipelines
8. **08-transactions** — Execute multi-document ACID transactions
9. **09-change-streams** — React to real-time changes in collections

## Prerequisites

- Go 1.21 or later
- MongoDB running on `localhost:27017`
- `mongosh` (MongoDB Shell) for manual verification

## Setup

```bash
# Install mongosh (if not already installed)
# https://www.mongodb.com/docs/mongodb-shell/install/

# Navigate to the project
cd part5-mongodb

# Download dependencies
go mod tidy

# Run any section
go run 01-connect/main.go
```

## Connection String

All examples use the default connection string:

```
mongodb://localhost:27017
```

Database used: `godb`
