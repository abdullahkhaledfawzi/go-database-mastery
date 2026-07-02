package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// 11-jsonb: Storing and querying JSONB data
// ---------------------------------------------------------------------------

// UserMetadata maps directly to the JSONB column in users.
// The json tags match the keys stored in PostgreSQL.
type UserMetadata struct {
	Role string `json:"role"`
	City string `json:"city"`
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
	// 1. CREATE TABLE with JSONB column
	// -----------------------------------------------------------------------
	fmt.Println("=== 1. JSONB table setup ===")
	pool.Exec(ctx, `DROP TABLE IF EXISTS products`)
	_, err = pool.Exec(ctx, `
		CREATE TABLE products (
			id       SERIAL PRIMARY KEY,
			name     VARCHAR(100) NOT NULL,
			details  JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Create table failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Created products table with JSONB column")

	// -----------------------------------------------------------------------
	// 2. Insert JSON data
	// -----------------------------------------------------------------------
	fmt.Println("\n=== 2. Insert JSONB data ===")

	// Insert as a JSON string literal
	_, err = pool.Exec(ctx, `
		INSERT INTO products (name, details) VALUES ($1, $2)
	`,
		"Laptop",
		`{"brand": "Apple", "model": "MacBook Pro", "specs": {"ram": 16, "storage": 512}, "tags": ["laptop", "premium"]}`,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Inserted: Laptop")

	// Insert using json_build_object (PostgreSQL function)
	_, err = pool.Exec(ctx, `
		INSERT INTO products (name, details) VALUES ($1, json_build_object(
			'brand', $2,
			'model', $3,
			'price', $4,
			'instock', true
		))
	`, "Phone", "Samsung", "Galaxy S24", 999.99)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Inserted: Phone")

	// Insert using Go struct marshaled to JSON
	details := UserMetadata{Role: "editor", City: "London"}
	detailsJSON, _ := json.Marshal(map[string]interface{}{
		"category": "accessories",
		"color":    "black",
		"price":    29.99,
	})
	_, err = pool.Exec(ctx, `
		INSERT INTO products (name, details) VALUES ($1, $2)
	`, "Headphones", string(detailsJSON))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Insert failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Inserted: Headphones (from struct: %+v)\n", details)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 3. Query JSONB with -> (returns JSON) and ->> (returns text)
	//    ->  returns a JSON element (keeps quotes for strings)
	//    ->> returns a JSON element as text (no quotes)
	// -----------------------------------------------------------------------
	fmt.Println("=== 3. Query with -> and ->> ===")
	rows, err := pool.Query(ctx, `
		SELECT
			name,
			details ->> 'brand' AS brand,
			details ->> 'model' AS model,
			details -> 'specs' ->> 'ram' AS ram
		FROM products
		WHERE details ? 'brand'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var brand, model, ram *string
		if err := rows.Scan(&name, &brand, &model, &ram); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %s: brand=%v model=%v ram=%v\n", name, brand, model, ram)
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 4. Query with @> (contains operator)
	//    @> checks if the left JSON contains the right JSON.
	//    This can use a GIN index for fast lookups!
	// -----------------------------------------------------------------------
	fmt.Println("=== 4. Query with @> (contains) ===")
	rows2, err := pool.Query(ctx, `
		SELECT name, details
		FROM products
		WHERE details @> '{"brand": "Apple"}'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows2.Close()

	for rows2.Next() {
		var name, details string
		if err := rows2.Scan(&name, &details); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %s: %s\n", name, details)
	}
	if err := rows2.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 5. Query with ? (key existence operator)
	//    ? checks if a key exists in the JSON object.
	// -----------------------------------------------------------------------
	fmt.Println("=== 5. Query with ? (key exists) ===")
	rows3, err := pool.Query(ctx, `
		SELECT name, details ->> 'price' AS price
		FROM products
		WHERE details ? 'price'
		ORDER BY (details ->> 'price')::numeric
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer rows3.Close()

	for rows3.Next() {
		var name string
		var price *string
		if err := rows3.Scan(&name, &price); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %s: $%v\n", name, price)
	}
	if err := rows3.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()

	// -----------------------------------------------------------------------
	// 6. Update JSONB — set individual keys
	// -----------------------------------------------------------------------
	fmt.Println("=== 6. Update JSONB fields ===")
	_, err = pool.Exec(ctx, `
		UPDATE products
		SET details = jsonb_set(details, '{price}', '799.99')
		WHERE name = 'Phone'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Updated Phone price to $799.99")

	// Add a new key
	_, err = pool.Exec(ctx, `
		UPDATE products
		SET details = details || '{"warranty": "2 years"}'
		WHERE name = 'Phone'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Added warranty key to Phone")

	// Remove a key
	_, err = pool.Exec(ctx, `
		UPDATE products
		SET details = details - 'instock'
		WHERE name = 'Phone'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Removed instock key from Phone")
	fmt.Println()

	// -----------------------------------------------------------------------
	// 7. Create GIN index for fast JSONB queries
	// -----------------------------------------------------------------------
	fmt.Println("=== 7. GIN index for JSONB ===")
	_, err = pool.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS idx_products_details ON products USING GIN (details)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Create index failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("  Created GIN index on products.details")
	fmt.Println("  Now @> and ? queries can use the index for fast lookups")
	fmt.Println()

	// -----------------------------------------------------------------------
	// 8. Scan JSONB into Go struct
	// -----------------------------------------------------------------------
	fmt.Println("=== 8. Scan JSONB into Go struct ===")
	var prodName string
	var prodDetails map[string]interface{}
	err = pool.QueryRow(ctx, `
		SELECT name, details FROM products WHERE name = 'Laptop'
	`).Scan(&prodName, &prodDetails)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Name: %s\n", prodName)
	fmt.Printf("  Details: %+v\n", prodDetails)

	// Scan into typed struct
	var laptopBrand string
	var laptopModel string
	err = pool.QueryRow(ctx, `
		SELECT
			details ->> 'brand' AS brand,
			details ->> 'model' AS model
		FROM products WHERE name = 'Laptop'
	`).Scan(&laptopBrand, &laptopModel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Typed scan: brand=%s model=%s\n", laptopBrand, laptopModel)
	fmt.Println()

	// -----------------------------------------------------------------------
	// 9. Query existing users.metadata JSONB column
	// -----------------------------------------------------------------------
	fmt.Println("=== 9. Users metadata JSONB ===")
	urows, err := pool.Query(ctx, `
		SELECT username, metadata ->> 'role' AS role, metadata ->> 'city' AS city
		FROM users
		WHERE metadata @> '{"role": "admin"}'
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}
	defer urows.Close()

	for urows.Next() {
		var username, role, city string
		if err := urows.Scan(&username, &role, &city); err != nil {
			fmt.Fprintf(os.Stderr, "Scan failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %s: role=%s city=%s\n", username, role, city)
	}
	if err := urows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Rows error: %v\n", err)
		os.Exit(1)
	}

	// Cleanup
	pool.Exec(ctx, `DROP TABLE IF EXISTS products`)
	fmt.Println("\nAll JSONB patterns demonstrated.")
}
