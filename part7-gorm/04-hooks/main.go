package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ───────── Models with Hooks ─────────

// Article implements GORM hooks for lifecycle events.
type Article struct {
	ID        uint           `gorm:"primaryKey"`
	Title     string         `gorm:"type:varchar(200);not null"`
	Slug      string         `gorm:"type:varchar(250);uniqueIndex"`
	Body      string         `gorm:"type:text"`
	Status    string         `gorm:"type:varchar(20);default:'draft'"`
	AuthorID  uint           `gorm:"not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// AuditLog records hook activity.
type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	TableName string    `gorm:"type:varchar(50)"`
	RecordID  uint
	Action    string    `gorm:"type:varchar(50)"`
	Details   string    `gorm:"type:text"`
	CreatedAt time.Time
}

// BeforeCreate runs before inserting a new record.
// Use this for: slug generation, default values, validation.
func (a *Article) BeforeCreate(tx *gorm.DB) error {
	fmt.Printf("[Hook] BeforeCreate: Generating slug for '%s'\n", a.Title)
	a.Slug = generateSlug(a.Title)

	if a.Status == "" {
		a.Status = "draft"
	}

	// Log the action
	logEntry := AuditLog{
		TableName: "articles",
		RecordID:  a.ID,
		Action:    "create",
		Details:   fmt.Sprintf("Creating article: %s (slug: %s)", a.Title, a.Slug),
	}
	tx.Create(&logEntry)

	return nil
}

// AfterCreate runs after inserting a new record.
// Use this for: notifications, sending emails, cache warming.
func (a *Article) AfterCreate(tx *gorm.DB) error {
	fmt.Printf("[Hook] AfterCreate: Article '%s' created with ID=%d, slug=%s\n", a.Title, a.ID, a.Slug)

	// Simulate sending a notification
	fmt.Printf("[Hook] AfterCreate: Would send 'New article published: %s' notification\n", a.Title)

	return nil
}

// BeforeUpdate runs before updating a record.
func (a *Article) BeforeUpdate(tx *gorm.DB) error {
	fmt.Printf("[Hook] BeforeUpdate: Updating article ID=%d '%s'\n", a.ID, a.Title)

	if tx.Statement.Changed("Title") {
		fmt.Println("[Hook] BeforeUpdate: Title changed, regenerating slug")
		a.Slug = generateSlug(a.Title)
	}

	logEntry := AuditLog{
		TableName: "articles",
		RecordID:  a.ID,
		Action:    "update",
		Details:   fmt.Sprintf("Updating article: %s", a.Title),
	}
	tx.Create(&logEntry)

	return nil
}

// AfterUpdate runs after updating a record.
func (a *Article) AfterUpdate(tx *gorm.DB) error {
	fmt.Printf("[Hook] AfterUpdate: Article ID=%d updated successfully\n", a.ID)
	return nil
}

// BeforeDelete runs before deleting a record.
func (a *Article) BeforeDelete(tx *gorm.DB) error {
	fmt.Printf("[Hook] BeforeDelete: Deleting article ID=%d '%s'\n", a.ID, a.Title)

	// Example: prevent deletion of published articles
	if a.Status == "published" {
		fmt.Printf("[Hook] BeforeDelete: BLOCKED - Cannot delete published article '%s'\n", a.Title)
		return fmt.Errorf("cannot delete published article: %s", a.Title)
	}

	logEntry := AuditLog{
		TableName: "articles",
		RecordID:  a.ID,
		Action:    "delete",
		Details:   fmt.Sprintf("Deleting article: %s", a.Title),
	}
	tx.Create(&logEntry)

	return nil
}

// AfterDelete runs after deleting a record.
func (a *Article) AfterDelete(tx *gorm.DB) error {
	fmt.Printf("[Hook] AfterDelete: Article ID=%d deleted\n", a.ID)
	return nil
}

// BeforeSave runs before both Create and Update.
// Use this for validation that applies to both operations.
func (a *Article) BeforeSave(tx *gorm.DB) error {
	fmt.Printf("[Hook] BeforeSave: Validating article '%s'\n", a.Title)

	a.Title = strings.TrimSpace(a.Title)
	if a.Title == "" {
		return fmt.Errorf("article title cannot be empty")
	}

	if len(a.Body) < 10 {
		fmt.Printf("[Hook] BeforeSave: Warning - Article body is very short (%d chars)\n", len(a.Body))
	}

	return nil
}

// AfterSave runs after both Create and Update.
func (a *Article) AfterSave(tx *gorm.DB) error {
	fmt.Printf("[Hook] AfterSave: Article '%s' saved successfully\n", a.Title)
	return nil
}

// AfterFind runs after a record is found/queried.
// Use this for: computing derived fields, access logging.
func (a *Article) AfterFind(tx *gorm.DB) error {
	fmt.Printf("[Hook] AfterFind: Found article '%s' (slug: %s)\n", a.Title, a.Slug)
	return nil
}

func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	return slug
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.AutoMigrate(&Article{}, &AuditLog{})
	db.Where("1 = 1").Delete(&AuditLog{})
	db.Where("1 = 1").Delete(&Article{})

	// ───────── CREATE (triggers BeforeCreate -> AfterCreate) ─────────
	fmt.Println("=== Creating Article ===")
	article := Article{
		Title:    "Understanding GORM Hooks",
		Body:     "GORM hooks let you run code at specific lifecycle points...",
		AuthorID: 1,
	}
	result := db.Create(&article)
	if result.Error != nil {
		fmt.Printf("Create error: %v\n", result.Error)
	}
	fmt.Printf("Created: ID=%d, Slug=%s, Status=%s\n\n", article.ID, article.Slug, article.Status)

	// ───────── UPDATE (triggers BeforeUpdate -> AfterUpdate) ─────────
	fmt.Println("=== Updating Article ===")
	article.Title = "GORM Hooks Complete Guide"
	db.Save(&article)
	fmt.Printf("Updated: Title='%s', Slug=%s\n\n", article.Title, article.Slug)

	// ───────── FIND (triggers AfterFind) ─────────
	fmt.Println("=== Finding Article ===")
	var found Article
	db.First(&found, article.ID)
	fmt.Printf("Found: %s\n\n", found.Title)

	// ───────── DELETE of draft (succeeds) ─────────
	fmt.Println("=== Deleting Draft Article ===")
	article.Status = "draft"
	db.Save(&article)
	db.Delete(&article)
	fmt.Println("Draft deletion succeeded\n")

	// ───────── DELETE of published (blocked by hook) ─────────
	fmt.Println("=== Attempting to Delete Published Article ===")
	pub := Article{
		Title:    "Published Article",
		Body:     "This article is published and should not be deletable.",
		Status:   "published",
		AuthorID: 1,
	}
	db.Create(&pub)
	err = db.Delete(&pub).Error
	if err != nil {
		fmt.Printf("Delete blocked: %v\n", err)
	}

	// ───────── SHOW AUDIT LOGS ─────────
	fmt.Println("\n=== Audit Log ===")
	var logs []AuditLog
	db.Order("id").Find(&logs)
	for _, l := range logs {
		fmt.Printf("[%d] %s on %s#%d: %s\n", l.ID, l.Action, l.TableName, l.RecordID, l.Details)
	}
}
