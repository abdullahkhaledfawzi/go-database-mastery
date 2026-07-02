package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 07-aggregations: COUNT, SUM, AVG, GROUP BY, HAVING
// ---------------------------------------------------------------------------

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
	// 1. COUNT — total number of posts
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. COUNT ===")
	var totalPosts int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM posts`).Scan(&totalPosts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Count failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Total posts: %d\n\n", totalPosts)

	// -----------------------------------------------------------------------
	// 2. COUNT with WHERE — published posts only
	// -----------------------------------------------------------------------
	fmt.Println("=== 2. COUNT with WHERE ===")
	var publishedPosts int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM posts WHERE published = true`).Scan(&publishedPosts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Count failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Published posts: %d\n\n", publishedPosts)

	// -----------------------------------------------------------------------
	// 3. GROUP BY — count posts per user
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. GROUP BY: Posts per user ===")
	rows, err := pool.Query(ctx, `
		SELECT u.username, COUNT(p.id) AS post_count
		FROM users u
		LEFT JOIN posts p ON u.id = p.user_id
		GROUP BY u.id, u.username
		ORDER BY post_count DESC
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	for rows.Next() {
		var username string
		var count int
		if err := rows.Scan(&username, &count); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %-10s %d posts\n", username, count)
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. GROUP BY with multiple columns — comments per post per user
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. GROUP BY multiple columns ===")
	rows2, err := pool.Query(ctx, `
		SELECT u.username, p.title, COUNT(c.id) AS comment_count
		FROM comments c
		JOIN users u ON c.user_id = u.id
		JOIN posts p ON c.post_id = p.id
		GROUP BY u.username, p.title
		ORDER BY comment_count DESC
		LIMIT 5
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows2.Close()

	for rows2.Next() {
		var username, title string
		var count int
		if err := rows2.Scan(&username, &title, &count); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %-10s on %-30s: %d comments\n", username, title, count)
	}
	if err := rows2.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 5. SUM and AVG — account balances
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. SUM and AVG ===")
	type AccountStats struct {
		TotalBalance float64
		AvgBalance   float64
		MinBalance   float64
		MaxBalance   float64
		AccountCount int
	}
	var stats AccountStats
	err = pool.QueryRow(ctx, `
		SELECT
			SUM(balance),
			AVG(balance),
			MIN(balance),
			MAX(balance),
			COUNT(*)
		FROM accounts
	`).Scan(&stats.TotalBalance, &stats.AvgBalance, &stats.MinBalance,
		&stats.MaxBalance, &stats.AccountCount)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Aggregation failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Total balance: $%.2f\n", stats.TotalBalance)
	fmt.Printf("  Average balance: $%.2f\n", stats.AvgBalance)
	fmt.Printf("  Min balance: $%.2f\n", stats.MinBalance)
	fmt.Printf("  Max balance: $%.2f\n", stats.MaxBalance)
	fmt.Printf("  Account count: %d\n\n", stats.AccountCount)

	// -----------------------------------------------------------------------
	// 6. HAVING — filter groups
	//    HAVING filters AFTER grouping (WHERE filters BEFORE grouping).
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. HAVING: Users with more than 1 post ===")
	hrows, err := pool.Query(ctx, `
		SELECT u.username, COUNT(p.id) AS post_count
		FROM users u
		JOIN posts p ON u.id = p.user_id
		GROUP BY u.id, u.username
		HAVING COUNT(p.id) > 1
		ORDER BY post_count DESC
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer hrows.Close()

	for hrows.Next() {
		var username string
		var count int
		if err := hrows.Scan(&username, &count); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %-10s %d posts\n", username, count)
	}
	if err := hrows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 7. HAVING with SUM — accounts with total balance > 1000
	// -----------------------------------------------------------------------
	fmt.Println("=== 7. HAVING with SUM: Users with total balance > $1000 ===")
	arows, err := pool.Query(ctx, `
		SELECT u.username, SUM(a.balance) AS total_balance
		FROM accounts a
		JOIN users u ON a.user_id = u.id
		GROUP BY u.id, u.username
		HAVING SUM(a.balance) > 1000
		ORDER BY total_balance DESC
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer arows.Close()

	for arows.Next() {
		var username string
		var total float64
		if err := arows.Scan(&username, &total); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %-10s total=$%.2f\n", username, total)
	}
	if err := arows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nAll aggregation patterns demonstrated.")
}
