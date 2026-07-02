package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 06-joins: INNER JOIN, LEFT JOIN, multi-table queries
// ---------------------------------------------------------------------------

// UserWithPosts represents a user joined with their posts.
type UserWithPosts struct {
	UserID    int
	Username  string
	Email     string
	PostID    int
	PostTitle string
	Published bool
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://postgres:secret@localhost:5432/go_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// -----------------------------------------------------------------------
	// 1. INNER JOIN — users with their posts
	//    Only returns rows where there is a match in both tables.
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. INNER JOIN: Users with their posts ===")
	rows, err := pool.Query(ctx, `
		SELECT u.id, u.username, u.email, p.id, p.title, p.published
		FROM users u
		INNER JOIN posts p ON u.id = p.user_id
		ORDER BY u.id, p.id
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	for rows.Next() {
		var userID int
		var username, email string
		var postID int
		var postTitle string
		var published bool
		if err := rows.Scan(&userID, &username, &email, &postID, &postTitle, &published); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  user=%-10s (id=%d)  post=%-30s  published=%v\n",
			username, userID, postTitle, published)
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 2. LEFT JOIN — all users, even those without posts
	//    Returns all rows from the left table; NULL for non-matching right rows.
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. LEFT JOIN: All users (even without posts) ===")
	lrows, err := pool.Query(ctx, `
		SELECT u.id, u.username, p.id AS post_id, p.title
		FROM users u
		LEFT JOIN posts p ON u.id = p.user_id
		ORDER BY u.id
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer lrows.Close()

	for lrows.Next() {
		var userID int
		var username string
		var postID *int    // pointer — can be NULL
		var postTitle *string // pointer — can be NULL
		if err := lrows.Scan(&userID, &username, &postID, &postTitle); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		if postID != nil {
			fmt.Printf("  user=%-10s (id=%d)  post_id=%d  title=%s\n",
				username, userID, *postID, *postTitle)
		} else {
			fmt.Printf("  user=%-10s (id=%d)  (no posts)\n", username, userID)
		}
	}
	if err := lrows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Multiple joins — posts with comments and commenter info
	//    Joins three tables: posts + comments + users
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Multiple JOINS: Posts with comments ===")
	jrows, err := pool.Query(ctx, `
		SELECT
			p.id    AS post_id,
			p.title AS post_title,
			c.id    AS comment_id,
			c.body  AS comment_body,
			u.username AS commenter
		FROM posts p
		INNER JOIN comments c ON p.id = c.post_id
		LEFT JOIN users u ON c.user_id = u.id
		ORDER BY p.id, c.id
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer jrows.Close()

	for jrows.Next() {
		var postID, commentID int
		var postTitle, commentBody, commenter string
		if err := jrows.Scan(&postID, &postTitle, &commentID, &commentBody, &commenter); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  post[%d] %q\n    comment[%d] by %s: %q\n",
			postID, postTitle, commentID, commenter, commentBody)
	}
	if err := jrows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Scan into a struct slice
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Scan into struct ===")
	var results []UserWithPosts
	srows, err := pool.Query(ctx, `
		SELECT u.id, u.username, u.email, p.id, p.title, p.published
		FROM users u
		INNER JOIN posts p ON u.id = p.user_id
		ORDER BY u.id
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer srows.Close()

	for srows.Next() {
		var item UserWithPosts
		if err := srows.Scan(&item.UserID, &item.Username, &item.Email,
			&item.PostID, &item.PostTitle, &item.Published); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		results = append(results, item)
	}
	if err := srows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	for _, r := range results {
		fmt.Printf("  %-10s -> %s\n", r.Username, r.PostTitle)
	}

	fmt.Println("\nAll JOIN patterns demonstrated.")
}
