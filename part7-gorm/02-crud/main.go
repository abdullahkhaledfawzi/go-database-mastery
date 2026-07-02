package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"type:varchar(100);not null"`
	Email     string         `gorm:"type:varchar(200);uniqueIndex;not null"`
	Age       int            `gorm:"default:18"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.AutoMigrate(&User{})
	db.Where("1 = 1").Delete(&User{}) // clear table for demo

	// ───────── CREATE ─────────

	// Single create
	user := User{Name: "Alice", Email: "alice@example.com", Age: 30}
	result := db.Create(&user)
	fmt.Printf("Created single user: ID=%d, Rows=%d, Error=%v\n", user.ID, result.RowsAffected, result.Error)

	// Batch create
	users := []User{
		{Name: "Bob", Email: "bob@example.com", Age: 25},
		{Name: "Charlie", Email: "charlie@example.com", Age: 35},
		{Name: "Diana", Email: "diana@example.com", Age: 28},
		{Name: "Eve", Email: "eve@example.com", Age: 22},
	}
	result = db.Create(&users)
	fmt.Printf("Batch created %d users\n", result.RowsAffected)

	// Create with error check
	user2 := User{Name: "Frank", Email: "alice@example.com", Age: 40}
	if err := db.Create(&user2).Error; err != nil {
		fmt.Printf("Expected duplicate error: %v\n", err)
	}

	// ───────── READ ─────────

	// First - get first record ordered by primary key
	var first User
	db.First(&first, 1)
	fmt.Printf("\nFirst user: %+v\n", first)

	// Find - get all records
	var allUsers []User
	db.Find(&allUsers)
	fmt.Printf("\nAll users count: %d\n", len(allUsers))

	// Where with placeholder
	var bob User
	db.Where("name = ?", "Bob").First(&bob)
	fmt.Printf("Found Bob: ID=%d, Age=%d\n", bob.ID, bob.Age)

	// Where with multiple conditions
	var results []User
	db.Where("age > ? AND age < ?", 20, 35).Find(&results)
	fmt.Printf("\nUsers aged 20-35: %d\n", len(results))
	for _, u := range results {
		fmt.Printf("  %s (age %d)\n", u.Name, u.Age)
	}

	// Struct condition - matches non-zero fields
	db.Where(&User{Name: "Alice"}).First(&first)
	fmt.Printf("\nAlice found by struct: ID=%d\n", first.ID)

	// Map condition
	db.Where(map[string]interface{}{"age": 25}).First(&bob)
	fmt.Printf("Bob found by map: ID=%d, Name=%s\n", bob.ID, bob.Name)

	// Not
	var notAlice []User
	db.Not("name = ?", "Alice").Find(&notAlice)
	fmt.Printf("\nUsers not Alice: %d\n", len(notAlice))

	// Or
	var orResults []User
	db.Where("age > ?", 30).Or("name = ?", "Bob").Find(&orResults)
	fmt.Printf("Users age>30 OR name=Bob: %d\n", len(orResults))

	// Select specific columns
	type UserNameEmail struct {
		Name  string
		Email string
	}
	var projections []UserNameEmail
	db.Model(&User{}).Select("name, email").Where("age > ?", 25).Scan(&projections)
	fmt.Println("\nProjected name+email (age>25):")
	for _, p := range projections {
		fmt.Printf("  %s - %s\n", p.Name, p.Email)
	}

	// ───────── UPDATE ─────────

	// Update single field
	db.Model(&user).Update("name", "Alice Updated")
	fmt.Printf("\nAfter single update: Name=%s\n", user.Name)

	// Updates with struct (only non-zero fields updated)
	db.Model(&user).Updates(User{Name: "Alice V2", Age: 31})
	fmt.Printf("After struct updates: Name=%s, Age=%d\n", user.Name, user.Age)

	// Updates with map (all specified fields updated regardless of zero value)
	db.Model(&user).Updates(map[string]interface{}{
		"name": "Alice Final",
		"age":  32,
	})
	fmt.Printf("After map updates: Name=%s, Age=%d\n", user.Name, user.Age)

	// Update with Where condition
	db.Model(&User{}).Where("age < ?", 25).Update("email", "updated@example.com")

	// Save - full update (all fields)
	user.Name = "Alice Saved"
	user.Age = 33
	db.Save(&user)
	fmt.Printf("After save: Name=%s, Age=%d\n", user.Name, user.Age)

	// ───────── DELETE ─────────

	// Soft delete (GORM default - sets deleted_at)
	db.Delete(&user)
	fmt.Printf("\nSoft deleted Alice (ID=%d)\n", user.ID)

	// Verify soft-deleted record is excluded from queries
	var count int64
	db.Model(&User{}).Count(&count)
	fmt.Printf("Users after soft delete: %d\n", count)

	// Hard delete - use Unscoped
	db.Unscoped().Delete(&user)
	fmt.Printf("Hard deleted Alice\n")

	// Batch soft delete
	db.Where("age < ?", 25).Delete(&User{})
	db.Model(&User{}).Count(&count)
	fmt.Printf("Users after batch delete (age<25): %d\n", count)

	// Unscoped to include soft-deleted records
	var allIncludingDeleted []User
	db.Unscoped().Find(&allIncludingDeleted)
	fmt.Printf("All records including soft-deleted: %d\n", len(allIncludingDeleted))

	// ───────── AGGREGATIONS ─────────

	// Count
	db.Model(&User{}).Count(&count)
	fmt.Printf("\nTotal active users: %d\n", count)

	// Count with condition
	var youngCount int64
	db.Model(&User{}).Where("age > ?", 28).Count(&youngCount)
	fmt.Printf("Users age>28: %d\n", youngCount)

	// Pluck - extract single column into slice
	var names []string
	db.Model(&User{}).Pluck("name", &names)
	fmt.Printf("All names: %v\n", names)

	// Distinct
	var distinctNames []string
	db.Model(&User{}).Distinct("name").Pluck("name", &distinctNames)
	fmt.Printf("Distinct names: %v\n", distinctNames)

	// Order
	var ordered []User
	db.Order("age desc").Find(&ordered)
	fmt.Println("\nOrdered by age desc:")
	for _, u := range ordered {
		fmt.Printf("  %s: %d\n", u.Name, u.Age)
	}

	// Limit and Offset (pagination)
	var page1 []User
	db.Limit(2).Offset(0).Find(&page1)
	fmt.Printf("\nPage 1 (limit 2): %v\n", page1)

	var page2 []User
	db.Limit(2).Offset(2).Find(&page2)
	fmt.Printf("Page 2 (limit 2, offset 2): %v\n", page2)
}
