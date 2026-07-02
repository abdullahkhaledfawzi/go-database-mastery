package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ───────── Models ─────────

// User has one Profile, has many Posts.
type User struct {
	ID      uint      `gorm:"primaryKey"`
	Name    string    `gorm:"type:varchar(100);not null"`
	Email   string    `gorm:"type:varchar(200);uniqueIndex;not null"`
	Profile *Profile  `gorm:"foreignKey:UserID"`
	Posts   []Post    `gorm:"foreignKey:UserID"`
}

// Profile belongs to User (has one).
type Profile struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint   `gorm:"uniqueIndex;not null"`
	Bio    string `gorm:"type:text"`
	Site   string `gorm:"type:varchar(200)"`
}

// Post belongs to User, has many Comments, many-to-many with Tag.
type Post struct {
	ID        uint       `gorm:"primaryKey"`
	UserID    uint       `gorm:"not null;index"`
	Title     string     `gorm:"type:varchar(200);not null"`
	Body      string     `gorm:"type:text"`
	Published bool       `gorm:"default:false"`
	User      User       `gorm:"foreignKey:UserID"`
	Comments  []Comment  `gorm:"foreignKey:PostID"`
	Tags      []Tag      `gorm:"many2many:post_tags;"`
}

// Comment belongs to Post.
type Comment struct {
	ID     uint   `gorm:"primaryKey"`
	PostID uint   `gorm:"not null;index"`
	Author string `gorm:"type:varchar(100);not null"`
	Body   string `gorm:"type:text;not null"`
	Post   Post   `gorm:"foreignKey:PostID"`
}

// Tag has many Posts via post_tags join table.
type Tag struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"type:varchar(50);uniqueIndex;not null"`
	Posts []Post `gorm:"many2many:post_tags;"`
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.AutoMigrate(&User{}, &Profile{}, &Post{}, &Comment{}, &Tag{})
	db.Where("1 = 1").Delete(&Comment{})
	db.Where("1 = 1").Delete(&Post{})
	db.Where("1 = 1").Delete(&Profile{})
	db.Where("1 = 1").Delete(&User{})
	db.Where("1 = 1").Delete(&Tag{})
	db.Exec("DELETE FROM post_tags")

	// ───────── CREATE WITH ASSOCIATIONS ─────────

	user := User{
		Name:  "Alice",
		Email: "alice@example.com",
		Profile: &Profile{
			Bio:  "Full-stack developer",
			Site: "https://alice.dev",
		},
		Posts: []Post{
			{
				Title: "Intro to GORM",
				Body:  "ORMs make database work easier...",
				Comments: []Comment{
					{Author: "Bob", Body: "Nice post!"},
					{Author: "Charlie", Body: "Very helpful."},
				},
				Tags: []Tag{
					{Name: "go"},
					{Name: "gorm"},
				},
			},
			{
				Title: "Database Design Tips",
				Body:  "Normalize your tables...",
				Comments: []Comment{
					{Author: "Diana", Body: "I learned a lot."},
				},
				Tags: []Tag{
					{Name: "database"},
					{Name: "design"},
				},
			},
		},
	}

	result := db.Create(&user)
	fmt.Printf("Created user ID=%d, Rows=%d\n", user.ID, result.RowsAffected)

	// ───────── PRELOAD (Eager Loading) ─────────

	fmt.Println("\n--- Preload: Eager Loading ---")

	// Preload specific association
	var users []User
	db.Preload("Profile").Find(&users)
	for _, u := range users {
		fmt.Printf("User: %s\n", u.Name)
		if u.Profile != nil {
			fmt.Printf("  Bio: %s\n", u.Profile.Bio)
		}
	}

	// Preload nested associations
	db.Preload("Posts").Preload("Posts.Comments").Preload("Posts.Tags").Find(&users)
	for _, u := range users {
		fmt.Printf("\nUser: %s\n", u.Name)
		for _, p := range u.Posts {
			fmt.Printf("  Post: %s\n", p.Title)
			for _, c := range p.Comments {
				fmt.Printf("    Comment by %s: %s\n", c.Author, c.Body)
			}
			for _, t := range p.Tags {
				fmt.Printf("    Tag: %s\n", t.Name)
			}
		}
	}

	// Preload all nested
	db.Preload("Posts.Tags").Preload("Posts.Comments").Find(&users)
	fmt.Println("\n--- Full Preload ---")
	for _, u := range users {
		fmt.Printf("User: %s (%d posts)\n", u.Name, len(u.Posts))
	}

	// Preload with conditions
	db.Preload("Posts", "published = ?", true).Find(&users)
	fmt.Println("\n--- Preload with condition (published only) ---")
	for _, u := range users {
		fmt.Printf("User: %s\n", u.Name)
		for _, p := range u.Posts {
			fmt.Printf("  Post: %s (published=%v)\n", p.Title, p.Published)
		}
	}

	// ───────── JOINS ─────────

	fmt.Println("\n--- Joins: SQL JOIN queries ---")

	// Inner join Post with User
	type PostWithUser struct {
		Post
		UserName string
	}
	var postsWithUser []PostWithUser
	db.Table("posts").Select("posts.*, users.name as user_name").
		Joins("JOIN users ON users.id = posts.user_id").
		Scan(&postsWithUser)
	for _, p := range postsWithUser {
		fmt.Printf("Post '%s' by %s\n", p.Title, p.UserName)
	}

	// Left join
	var allUsers []User
	db.Joins("Profile").Find(&allUsers)

	// ───────── MANAGE ASSOCIATIONS ─────────

	fmt.Println("\n--- Managing Associations ---")

	// Append new post to existing user
	newPost := Post{Title: "New Post", Body: "Created via Append", Published: true}
	db.Model(&user).Association("Posts").Append(&newPost)
	fmt.Printf("Appended new post ID=%d to %s\n", newPost.ID, user.Name)

	// Count
	count := db.Model(&user).Association("Posts").Count()
	fmt.Printf("Total posts for %s: %d\n", user.Name, count)

	// Replace all posts
	replacePosts := []Post{{Title: "Replaced Post", Body: "This replaces all", Published: false}}
	db.Model(&user).Association("Posts").Replace(&replacePosts)
	count = db.Model(&user).Association("Posts").Count()
	fmt.Printf("After replace, posts count: %d\n", count)

	// Delete specific association
	db.Model(&user).Association("Posts").Delete(&replacePosts[0])
	count = db.Model(&user).Association("Posts").Count()
	fmt.Printf("After delete, posts count: %d\n", count)

	// Clear all associations
	db.Model(&user).Association("Posts").Clear()
	count = db.Model(&user).Association("Posts").Count()
	fmt.Printf("After clear, posts count: %d\n", count)

	// ───────── MANY-TO-MANY ─────────

	fmt.Println("\n--- Many-to-Many: Tags ---")

	tagGo := Tag{Name: "go"}
	tagGorm := Tag{Name: "gorm"}
	db.FirstOrCreate(&tagGo, Tag{Name: "go"})
	db.FirstOrCreate(&tagGorm, Tag{Name: "gorm"})

	newPost2 := Post{Title: "Tagged Post", Body: "Has tags", UserID: user.ID}
	db.Create(&newPost2)
	db.Model(&newPost2).Association("Tags").Append(&tagGo, &tagGorm)

	tagCount := db.Model(&newPost2).Association("Tags").Count()
	fmt.Printf("Tags on post '%s': %d\n", newPost2.Title, tagCount)

	// Query posts by tag
	var taggedPosts []Post
	db.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
		Joins("JOIN tags ON tags.id = post_tags.tag_id").
		Where("tags.name = ?", "go").
		Find(&taggedPosts)
	fmt.Printf("Posts tagged 'go': %d\n", len(taggedPosts))
}
