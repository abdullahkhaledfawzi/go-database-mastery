package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ───────── GORM Model ─────────

type GormProduct struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"type:varchar(200);not null"`
	Price     float64        `gorm:"type:decimal(10,2);not null"`
	Category  string         `gorm:"type:varchar(100);not null;index"`
	Stock     int            `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	// ───────── GORM Connection ─────────
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("GORM connect failed: %v", err)
	}

	// ───────── Raw SQL Connection ─────────
	rawDB, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Raw SQL connect failed: %v", err)
	}
	defer rawDB.Close()

	gormDB.AutoMigrate(&GormProduct{})
	gormDB.Where("1 = 1").Delete(&GormProduct{})

	fmt.Println("========================================")
	fmt.Println("  GORM vs Raw SQL — Side by Side")
	fmt.Println("========================================\n")

	// ───────── 1. CREATE ─────────
	fmt.Println("=== 1. CREATE ===")

	// GORM create
	gStart := time.Now()
	for i := 0; i < 1000; i++ {
		p := GormProduct{
			Name:     fmt.Sprintf("Product %d", i),
			Price:    float64(i) * 9.99,
			Category: "electronics",
			Stock:    100,
		}
		gormDB.Create(&p)
	}
	gCreateTime := time.Since(gStart)

	// Clear for raw test
	gormDB.Where("1 = 1").Delete(&GormProduct{})

	// Raw SQL create
	rStart := time.Now()
	for i := 0; i < 1000; i++ {
		rawDB.Exec(
			"INSERT INTO gorm_products (name, price, category, stock, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)",
			fmt.Sprintf("Product %d", i), float64(i)*9.99, "electronics", 100, time.Now(), time.Now(),
		)
	}
	rCreateTime := time.Since(rStart)

	fmt.Printf("Create 1000 records:\n")
	fmt.Printf("  GORM:  %v\n", gCreateTime)
	fmt.Printf("  Raw:   %v\n", rCreateTime)
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gCreateTime, rCreateTime), ratio(gCreateTime, rCreateTime))

	// ───────── 2. READ (SELECT) ─────────
	fmt.Println("=== 2. READ ===")

	// GORM read
	gStart = time.Now()
	var gormProducts []GormProduct
	gormDB.Where("price > ?", 100).Order("price DESC").Limit(10).Find(&gormProducts)
	gReadTime := time.Since(gStart)

	// Raw read
	rStart = time.Now()
	rows, err := rawDB.Query("SELECT id, name, price, category, stock, created_at, updated_at FROM gorm_products WHERE price > $1 ORDER BY price DESC LIMIT 10", 100.0)
	if err != nil {
		log.Fatal(err)
	}
	var rawProducts []GormProduct
	for rows.Next() {
		var p GormProduct
		rows.Scan(&p.ID, &p.Name, &p.Price, &p.Category, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
		rawProducts = append(rawProducts, p)
	}
	rows.Close()
	rReadTime := time.Since(rStart)

	fmt.Printf("Read 10 records (price > 100, order by price desc):\n")
	fmt.Printf("  GORM:  %v (%d results)\n", gReadTime, len(gormProducts))
	fmt.Printf("  Raw:   %v (%d results)\n", rReadTime, len(rawProducts))
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gReadTime, rReadTime), ratio(gReadTime, rReadTime))

	// ───────── 3. UPDATE ─────────
	fmt.Println("=== 3. UPDATE ===")

	// GORM update
	gStart = time.Now()
	gormDB.Model(&GormProduct{}).Where("category = ?", "electronics").Update("stock", 200)
	gUpdateTime := time.Since(gStart)

	// Raw update
	rStart = time.Now()
	rawDB.Exec("UPDATE gorm_products SET stock = $1 WHERE category = $2", 200, "electronics")
	rUpdateTime := time.Since(rStart)

	fmt.Printf("Update all products (set stock=200):\n")
	fmt.Printf("  GORM:  %v\n", gUpdateTime)
	fmt.Printf("  Raw:   %v\n", rUpdateTime)
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gUpdateTime, rUpdateTime), ratio(gUpdateTime, rUpdateTime))

	// ───────── 4. DELETE ─────────
	fmt.Println("=== 4. DELETE ===")

	// GORM delete
	gStart = time.Now()
	gormDB.Where("price < ?", 50).Delete(&GormProduct{})
	gDeleteTime := time.Since(gStart)

	// Raw delete
	rStart = time.Now()
	rawDB.Exec("DELETE FROM gorm_products WHERE price < $1", 50.0)
	rDeleteTime := time.Since(rStart)

	fmt.Printf("Delete products (price < 50):\n")
	fmt.Printf("  GORM:  %v\n", gDeleteTime)
	fmt.Printf("  Raw:   %v\n", rDeleteTime)
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gDeleteTime, rDeleteTime), ratio(gDeleteTime, rDeleteTime))

	// ───────── 5. AGGREGATE + GROUP BY ─────────
	fmt.Println("=== 5. AGGREGATE + GROUP BY ===")

	// GORM aggregate
	gStart = time.Now()
	type CategoryStats struct {
		Category string
		AvgPrice float64
		Count    int64
	}
	var gormStats []CategoryStats
	gormDB.Model(&GormProduct{}).
		Select("category, AVG(price) as avg_price, COUNT(*) as count").
		Group("category").
		Having("COUNT(*) > ?", 0).
		Scan(&gormStats)
	gAggTime := time.Since(gStart)

	// Raw aggregate
	rStart = time.Now()
	var rawStats []CategoryStats
	rows2, err := rawDB.Query(
		"SELECT category, AVG(price) as avg_price, COUNT(*) as count FROM gorm_products GROUP BY category HAVING COUNT(*) > $1", 0)
	if err == nil {
		for rows2.Next() {
			var s CategoryStats
			rows2.Scan(&s.Category, &s.AvgPrice, &s.Count)
			rawStats = append(rawStats, s)
		}
		rows2.Close()
	}
	rAggTime := time.Since(rStart)

	fmt.Printf("Aggregate by category:\n")
	fmt.Printf("  GORM:  %v\n", gAggTime)
	fmt.Printf("  Raw:   %v\n", rAggTime)
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gAggTime, rAggTime), ratio(gAggTime, rAggTime))

	// ───────── 6. COMPLEX QUERY (JOIN + subquery) ─────────
	fmt.Println("=== 6. COMPLEX QUERY ===")

	type OrderResult struct {
		UserName string
		Total    float64
	}

	// GORM complex query
	gStart = time.Now()
	gormDB.Raw(`
		SELECT name as user_name, SUM(price) as total
		FROM gorm_products
		WHERE category = $1
		GROUP BY name
		HAVING SUM(price) > $2
		ORDER BY total DESC
		LIMIT 5
	`, "electronics", 100.0).Scan(&[]OrderResult{})
	gComplexTime := time.Since(gStart)

	// Raw complex query
	rStart = time.Now()
	rawDB.Query(`
		SELECT name as user_name, SUM(price) as total
		FROM gorm_products
		WHERE category = $1
		GROUP BY name
		HAVING SUM(price) > $2
		ORDER BY total DESC
		LIMIT 5
	`, "electronics", 100.0)
	rComplexTime := time.Since(rStart)

	fmt.Printf("Complex grouped query:\n")
	fmt.Printf("  GORM:  %v\n", gComplexTime)
	fmt.Printf("  Raw:   %v\n", rComplexTime)
	fmt.Printf("  Winner: %s (%.1fx faster)\n\n", winner(gComplexTime, rComplexTime), ratio(gComplexTime, rComplexTime))

	// ───────── READABILITY COMPARISON ─────────
	fmt.Println("=== 7. READABILITY COMPARISON ===")
	fmt.Println(`
GORM (fluent, type-safe):
  db.Model(&Product{}).
    Select("category, AVG(price) as avg_price, COUNT(*) as count").
    Where("created_at > ?", time.Now().Add(-24*time.Hour)).
    Group("category").
    Having("COUNT(*) > ?", 10).
    Order("avg_price DESC").
    Limit(5).
    Scan(&results)

Raw SQL (full control):
  SELECT category, AVG(price) as avg_price, COUNT(*) as count
  FROM products
  WHERE created_at > $1
  GROUP BY category
  HAVING COUNT(*) > $2
  ORDER BY avg_price DESC
  LIMIT 5`)

	// ───────── DECISION TABLE ─────────
	fmt.Println("\n=== WHEN TO USE WHICH ===")
	fmt.Println(`
  | Scenario                      | GORM      | Raw SQL   |
  |-------------------------------|-----------|-----------|
  | Simple CRUD                   | Best      | Overkill  |
  | Complex JOINs                 | Painful   | Natural   |
  | Bulk operations (10k+ rows)   | Slow      | Fast      |
  | Rapid prototyping             | Best      | Slow      |
  | Performance critical          | Bad       | Best      |
  | Type safety                   | Best      | None      |
  | Database-specific features    | Limited   | Full      |
  | Migration cost (GORM→raw)     | —         | Real cost |
  | Readability                   | Excellent | Verbose   |
  | Maintenance (schema changes)  | Auto      | Manual    |`)
}

func winner(gorm, raw time.Duration) string {
	if gorm < raw {
		return "GORM"
	}
	return "Raw SQL"
}

func ratio(gorm, raw time.Duration) float64 {
	if gorm == 0 || raw == 0 {
		return 0
	}
	if gorm > raw {
		return float64(gorm) / float64(raw)
	}
	return float64(raw) / float64(gorm)
}
