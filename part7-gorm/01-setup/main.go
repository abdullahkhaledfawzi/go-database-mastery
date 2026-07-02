package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// User represents a user table.
// gorm tags control column name, type, constraints, and indexes.
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Email     string         `gorm:"column:email;type:varchar(200);uniqueIndex;not null" json:"email"`
	Age       int            `gorm:"column:age;default:18" json:"age"`
	Role      string         `gorm:"column:role;type:varchar(50);default:'user'" json:"role"`
	Active    bool           `gorm:"column:active;default:true" json:"active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships declared via gorm tags
	Profile *Profile `gorm:"foreignKey:UserID" json:"profile,omitempty"`
	Posts   []Post   `gorm:"foreignKey:UserID" json:"posts,omitempty"`
}

// Profile has a one-to-one relationship with User.
type Profile struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"uniqueIndex;not null" json:"user_id"`
	Bio    string `gorm:"type:text" json:"bio"`
	Avatar string `gorm:"type:varchar(500)" json:"avatar"`
}

// Post has a many-to-one with User and many-to-many with Tag.
type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Title     string         `gorm:"type:varchar(200);not null" json:"title"`
	Body      string         `gorm:"type:text" json:"body"`
	Published bool           `gorm:"default:false" json:"published"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	User     User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Comments []Comment `gorm:"foreignKey:PostID" json:"comments,omitempty"`
	Tags     []Tag     `gorm:"many2many:post_tags;" json:"tags,omitempty"`
}

// Comment belongs to Post.
type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	PostID    uint           `gorm:"not null;index" json:"post_id"`
	Author    string         `gorm:"type:varchar(100);not null" json:"author"`
	Body      string         `gorm:"type:text;not null" json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Tag is a many-to-many partner of Post.
type Tag struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	fmt.Println("Connected to database successfully")

	// AutoMigrate creates/updates tables to match struct definitions.
	// It does NOT drop columns or indexes.
	err = db.AutoMigrate(&User{}, &Profile{}, &Post{}, &Comment{}, &Tag{})
	if err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	fmt.Println("AutoMigrate completed successfully")

	// Demonstrate creating records with the models
	user := User{
		Name:  "Alice",
		Email: "alice@example.com",
		Age:   30,
		Profile: &Profile{
			Bio:    "Go developer and database enthusiast",
			Avatar: "https://example.com/alice.jpg",
		},
		Posts: []Post{
			{
				Title:     "Getting Started with GORM",
				Body:      "GORM is a powerful ORM for Go...",
				Published: true,
				Comments: []Comment{
					{Author: "Bob", Body: "Great article!"},
				},
				Tags: []Tag{
					{Name: "go"},
					{Name: "gorm"},
					{Name: "database"},
				},
			},
			{
				Title:     "Advanced GORM Techniques",
				Body:      "Let's explore hooks and transactions...",
				Published: false,
			},
		},
	}

	result := db.Create(&user)
	fmt.Printf("Created user with ID: %d, Rows affected: %d\n", user.ID, result.RowsAffected)

	// Query back to verify relationships
	var found User
	db.Preload("Profile").Preload("Posts").Preload("Posts.Comments").Preload("Posts.Tags").First(&found, user.ID)

	fmt.Printf("\nUser: %s (%s)\n", found.Name, found.Email)
	if found.Profile != nil {
		fmt.Printf("  Bio: %s\n", found.Profile.Bio)
	}
	for _, post := range found.Posts {
		fmt.Printf("  Post: %s [published=%v]\n", post.Title, post.Published)
		for _, comment := range post.Comments {
			fmt.Printf("    Comment by %s: %s\n", comment.Author, comment.Body)
		}
		for _, tag := range post.Tags {
			fmt.Printf("    Tag: %s\n", tag.Name)
		}
	}
}
