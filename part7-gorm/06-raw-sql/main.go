package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"type:varchar(100)"`
	Email string `gorm:"type:varchar(200)"`
	Age   int
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.AutoMigrate(&User{})
	db.Where("1 = 1").Delete(&User{})

	// Seed data
	users := []User{
		{Name: "Alice", Email: "alice@example.com", Age: 30},
		{Name: "Bob", Email: "bob@example.com", Age: 25},
		{Name: "Charlie", Email: "charlie@example.com", Age: 35},
		{Name: "Diana", Email: "diana@example.com", Age: 28},
		{Name: "Eve", Email: "eve@example.com", Age: 22},
	}
	db.Create(&users)

	// ───────── RAW: Query single record ─────────
	fmt.Println("=== Raw: SELECT single record ===")
	var user User
	db.Raw("SELECT * FROM users WHERE id = ?", 1).Scan(&user)
	fmt.Printf("User: %+v\n\n", user)

	// ───────── RAW: Query multiple records ─────────
	fmt.Println("=== Raw: SELECT multiple records ===")
	var allUsers []User
	db.Raw("SELECT * FROM users WHERE age > ?", 25).Scan(&allUsers)
	for _, u := range allUsers {
		fmt.Printf("  %s (age %d)\n", u.Name, u.Age)
	}
	fmt.Println()

	// ───────── RAW: Exec (UPDATE, INSERT, DELETE) ─────────
	fmt.Println("=== Raw: UPDATE ===")
	result := db.Exec("UPDATE users SET name = ? WHERE id = ?", "Alice Updated", 1)
	fmt.Printf("Rows affected: %d, Error: %v\n\n", result.RowsAffected, result.Error)

	// ───────── RAW: Aggregate ─────────
	fmt.Println("=== Raw: Aggregate ===")
	type AgeStats struct {
		AvgAge   float64
		MinAge   int
		MaxAge   int
		UserCount int
	}
	var stats AgeStats
	db.Raw("SELECT AVG(age) as avg_age, MIN(age) as min_age, MAX(age) as max_age, COUNT(*) as user_count FROM users").
		Scan(&stats)
	fmt.Printf("Stats: Avg=%.1f, Min=%d, Max=%d, Count=%d\n\n", stats.AvgAge, stats.MinAge, stats.MaxAge, stats.UserCount)

	// ───────── RAW: INSERT ─────────
	fmt.Println("=== Raw: INSERT ===")
	db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)", "Frank", "frank@example.com", 40)
	fmt.Println("Inserted Frank via raw SQL\n")

	// ───────── RAW: DELETE ─────────
	fmt.Println("=== Raw: DELETE ===")
	db.Exec("DELETE FROM users WHERE age < ?", 23)
	fmt.Println("Deleted users under 23\n")

	// ───────── TABLE + SELECT (GORM fluent raw) ─────────
	fmt.Println("=== Table + Select (fluent raw) ===")
	type UserSummary struct {
		Name  string
		Email string
	}
	var summaries []UserSummary
	db.Table("users").Select("name, email").Where("age > ?", 24).Order("name").Scan(&summaries)
	for _, s := range summaries {
		fmt.Printf("  %s - %s\n", s.Name, s.Email)
	}
	fmt.Println()

	// ───────── COMBINING GORM WITH RAW ─────────
	fmt.Println("=== GORM + Raw combined ===")
	var filteredUsers []User
	db.Where("age > ?", 28).Raw("SELECT * FROM users WHERE age < ?", 40).Scan(&filteredUsers)
	fmt.Printf("Users with age 28 < age < 40: %d\n", len(filteredUsers))
	for _, u := range filteredUsers {
		fmt.Printf("  %s (age %d)\n", u.Name, u.Age)
	}
	fmt.Println()

	// ───────── SQL BUILDER ─────────
	fmt.Println("=== GORM SQL Builder ===")
	var builderUsers []User
	db.Select("name, email, age").
		Table("users").
		Where("age >= ?", 25).
		Order("age DESC").
		Limit(3).
		Offset(0).
		Scan(&builderUsers)
	fmt.Println("Top 3 oldest users (age >= 25):")
	for _, u := range builderUsers {
		fmt.Printf("  %s: %d\n", u.Name, u.Age)
	}
	fmt.Println()

	// ───────── SUBQUERY ─────────
	fmt.Println("=== Subquery ===")
	var subUsers []User
	db.Where("age > (?)", db.Table("users").Select("AVG(age)").Where("1 = 1")).
		Find(&subUsers)
	fmt.Printf("Users above average age (%d found):\n", len(subUsers))
	for _, u := range subUsers {
		fmt.Printf("  %s (age %d)\n", u.Name, u.Age)
	}
	fmt.Println()

	// ───────── NAMED SCOPES + RAW ─────────
	fmt.Println("=== Named Query ===")
	olderThan := func(age int) func(db *gorm.DB) *gorm.DB {
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("age > ?", age)
		}
	}
	var scopeUsers []User
	db.Scopes(olderThan(30)).Find(&scopeUsers)
	fmt.Printf("Users older than 30: %d\n", len(scopeUsers))
	for _, u := range scopeUsers {
		fmt.Printf("  %s (age %d)\n", u.Name, u.Age)
	}

	// ───────── WHEN TO USE RAW ─────────
	fmt.Println("\n--- When to Use Raw SQL ---")
	fmt.Println("1. Complex JOINs with CTEs")
	fmt.Println("2. Window functions (ROW_NUMBER, RANK, etc.)")
	fmt.Println("3. Database-specific features (PostgreSQL arrays, JSONB)")
	fmt.Println("4. Performance-critical bulk operations")
	fmt.Println("5. Complex aggregations with GROUP BY + HAVING")
	fmt.Println("6. Database migrations that GORM can't express")
}
