-- ============================================================
-- PostgreSQL Setup for Go Database Mastery Guide — Part 3
-- ============================================================
-- Run this file to create the database and seed sample data:
--   psql -U postgres -f setup.sql
-- ============================================================

-- Create the database
CREATE DATABASE go_db
    WITH ENCODING = 'UTF8'
    LC_COLLATE = 'en_US.UTF-8'
    LC_CTYPE = 'en_US.UTF-8'
    TEMPLATE = template0;

-- Connect to the new database
\c go_db;

-- ============================================================
-- 1. Users table
-- ============================================================
CREATE TABLE users (
    id          SERIAL PRIMARY KEY,
    username    VARCHAR(50)  UNIQUE NOT NULL,
    email       VARCHAR(100) UNIQUE NOT NULL,
    age         INT DEFAULT 0,
    is_active   BOOLEAN DEFAULT true,
    metadata    JSONB DEFAULT '{}',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 2. Posts table
-- ============================================================
CREATE TABLE posts (
    id          SERIAL PRIMARY KEY,
    user_id     INT REFERENCES users(id) ON DELETE SET NULL,
    title       VARCHAR(200) NOT NULL,
    content     TEXT,
    published   BOOLEAN DEFAULT false,
    tags        TEXT[] DEFAULT '{}',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 3. Comments table
-- ============================================================
CREATE TABLE comments (
    id          SERIAL PRIMARY KEY,
    post_id     INT REFERENCES posts(id) ON DELETE CASCADE,
    user_id     INT REFERENCES users(id) ON DELETE SET NULL,
    body        TEXT NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 4. Accounts table (for transaction examples)
-- ============================================================
CREATE TABLE accounts (
    id      SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) NOT NULL,
    name    VARCHAR(100) NOT NULL,
    balance NUMERIC(12, 2) NOT NULL DEFAULT 0.00
);

-- ============================================================
-- 5. Sample data — Users
-- ============================================================
INSERT INTO users (username, email, age, metadata)
VALUES
    ('alice',   'alice@example.com',   30, '{"role":"admin","city":"New York"}'),
    ('bob',     'bob@example.com',     25, '{"role":"editor","city":"London"}'),
    ('charlie', 'charlie@example.com', 35, '{"role":"viewer","city":"Paris"}'),
    ('diana',   'diana@example.com',   28, '{"role":"editor","city":"Tokyo"}'),
    ('eve',     'eve@example.com',     22, '{"role":"viewer","city":"Berlin"}');

-- ============================================================
-- 6. Sample data — Posts
-- ============================================================
INSERT INTO posts (user_id, title, content, published, tags)
VALUES
    (1, 'Getting Started with Go',
        'Go is a statically typed language designed at Google.', true,
        ARRAY['go','tutorial','beginner']),
    (1, 'PostgreSQL Tips',
        'PostgreSQL is a powerful open-source database.', true,
        ARRAY['postgresql','tips','database']),
    (2, 'Building REST APIs',
        'REST APIs are the backbone of modern web apps.', true,
        ARRAY['api','rest','web']),
    (3, 'Introduction to Docker',
        'Docker containers package applications.', false,
        ARRAY['docker','devops','containers']),
    (3, 'Go Concurrency Patterns',
        'Goroutines and channels make concurrency easy.', true,
        ARRAY['go','concurrency','advanced']),
    (2, 'Advanced SQL Queries',
        'Window functions and CTEs simplify complex queries.', true,
        ARRAY['sql','advanced','database']),
    (4, 'Kubernetes for Beginners',
        'Kubernetes orchestrates containerized applications.', false,
        ARRAY['kubernetes','devops','cloud']),
    (5, 'TypeScript vs Go',
        'TypeScript and Go serve different purposes.', true,
        ARRAY['go','typescript','comparison']);

-- ============================================================
-- 7. Sample data — Comments
-- ============================================================
INSERT INTO comments (post_id, user_id, body)
VALUES
    (1, 2, 'Great introduction! Very helpful for beginners.'),
    (1, 3, 'I wish I had this when I started learning Go.'),
    (2, 1, 'Thanks for sharing these PostgreSQL tips!'),
    (2, 4, 'The vacuum tips saved me hours of debugging.'),
    (3, 5, 'REST APIs are so important, nice overview.'),
    (4, 1, 'Docker is amazing, looking forward to part 2.'),
    (5, 2, 'Goroutines are incredibly lightweight.'),
    (5, 3, 'Channel patterns are elegant — nice examples.'),
    (6, 4, 'Window functions changed how I write SQL.'),
    (7, 1, 'Kubernetes has a steep learning curve but worth it.'),
    (8, 5, 'TypeScript and Go complement each other well.'),
    (8, 2, 'Go wins on performance, TypeScript on ecosystem.');

-- ============================================================
-- 8. Sample data — Accounts (for transaction examples)
-- ============================================================
INSERT INTO accounts (user_id, name, balance)
VALUES
    (1, 'Alice Checking',  1000.00),
    (1, 'Alice Savings',   5000.00),
    (2, 'Bob Checking',    750.00),
    (3, 'Charlie Savings', 3200.00),
    (4, 'Diana Checking',  150.00);

-- ============================================================
-- 9. Indexes
-- ============================================================
CREATE INDEX idx_posts_user_id   ON posts(user_id);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_user_id ON comments(user_id);
CREATE INDEX idx_accounts_user_id ON accounts(user_id);

-- GIN index for JSONB queries
CREATE INDEX idx_users_metadata ON users USING GIN (metadata);

-- GIN index for array queries on tags
CREATE INDEX idx_posts_tags ON posts USING GIN (tags);

-- ============================================================
-- Done!
-- ============================================================
SELECT 'Database "go_db" created with sample data!' AS status;
