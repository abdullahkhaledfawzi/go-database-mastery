// NoSQL Injection Prevention — MongoDB
//
// This file demonstrates ALL techniques for preventing NoSQL injection in Go.
// Every query validates input types and uses strict filtering.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ============================================================
// SUPPORTING TYPES
// ============================================================

// User represents a MongoDB user document
type User struct {
	ID       string `bson:"_id,omitempty" json:"id"`
	Username string `bson:"username" json:"username"`
	Password string `bson:"password" json:"password"`
	Email    string `bson:"email" json:"email"`
	Role     string `bson:"role" json:"role"`
}

// LoginRequest is a typed struct — attackers cannot inject operators
type LoginRequest struct {
	Username string `bson:"username" json:"username"`
	Password string `bson:"password" json:"password"`
}

// SearchRequest is a typed struct for search operations
type SearchRequest struct {
	Username string `bson:"username" json:"username"`
	Email    string `bson:"email" json:"email"`
	Role     string `bson:"role" json:"role"`
}

// ============================================================
// TECHNIQUE 1: Type Assertion Validation
// ============================================================
// When deserializing JSON into interface{}, validate the type BEFORE
// using it in a query. Reject non-string values.

func validateStringInput(input interface{}) (string, error) {
	str, ok := input.(string)
	if !ok {
		return "", fmt.Errorf("expected string, got %T", input)
	}
	return str, nil
}

// safeLoginWithTypeAssertion validates types before querying
func safeLoginWithTypeAssertion(collection *mongo.Collection, ctx context.Context, username, password interface{}) (*User, error) {
	// Validate types FIRST
	validUsername, err := validateStringInput(username)
	if err != nil {
		return nil, fmt.Errorf("invalid username type: %w", err)
	}

	validPassword, err := validateStringInput(password)
	if err != nil {
		return nil, fmt.Errorf("invalid password type: %w", err)
	}

	// Now safe — both values are guaranteed strings
	filter := bson.M{
		"username": validUsername,
		"password": validPassword,
	}

	fmt.Printf("  [SAFE FILTER]: {username: %q, password: %q}\n", validUsername, validPassword)

	var result User
	err = collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("query error: %w", err)
	}
	return &result, nil
}

// ============================================================
// TECHNIQUE 2: Use bson.M with Strict Types
// ============================================================
// Always cast values to explicit types before using in queries.
// This prevents operator injection because $ne, $gt, etc. are
// rejected when the value is a string.

func safeLoginWithStrictTypes(collection *mongo.Collection, ctx context.Context, username, password string) (*User, error) {
	// Values are explicitly strings — no operators possible
	filter := bson.M{
		"username": username, // string type enforced
		"password": password, // string type enforced
	}

	fmt.Printf("  [SAFE FILTER]: {username: %q, password: %q}\n", username, password)

	var result User
	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("query error: %w", err)
	}
	return &result, nil
}

// ============================================================
// TECHNIQUE 3: Input Validation
// ============================================================
// Validate content, length, and characters BEFORE the query.

var (
	// Only allow alphanumeric, underscore, hyphen, dot, @
	validUsernameChars = regexp.MustCompile(`^[a-zA-Z0-9_\-\.@]+$`)
	validEmailChars    = regexp.MustCompile(`^[a-zA-Z0-9_\-\.@+\s]+$`)
)

func validateLoginInput(username, password string) error {
	// Length validation
	if len(username) == 0 || utf8.RuneCountInString(username) == 0 {
		return errors.New("username must not be empty")
	}
	if len(password) == 0 || utf8.RuneCountInString(password) == 0 {
		return errors.New("password must not be empty")
	}

	// Max length
	if len(username) > 100 {
		return errors.New("username must be 100 characters or less")
	}
	if len(password) > 200 {
		return errors.New("password must be 200 characters or less")
	}

	// Character validation — reject injection operators
	if strings.ContainsAny(username, "{}[]$\"'`) {
		return errors.New("invalid characters in username")
	}
	if strings.ContainsAny(password, "{}[]$\"'`) {
		return errors.New("invalid characters in password")
	}

	// Regex pattern validation
	if !validUsernameChars.MatchString(username) {
		return errors.New("username contains invalid characters")
	}

	return nil
}

func safeLoginWithValidation(collection *mongo.Collection, ctx context.Context, username, password string) (*User, error) {
	// Validate BEFORE query
	if err := validateLoginInput(username, password); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	filter := bson.M{
		"username": username,
		"password": password,
	}

	fmt.Printf("  [SAFE FILTER]: {username: %q, password: %q}\n", username, password)

	var result User
	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("query error: %w", err)
	}
	return &result, nil
}

// ============================================================
// TECHNIQUE 4: Using Struct Instead of bson.M
// ============================================================
// When you deserialize JSON directly into a struct, MongoDB operators
// in the JSON payload are IGNORED because the struct only has string fields.

func safeLoginWithStruct(collection *mongo.Collection, ctx context.Context, req LoginRequest) (*User, error) {
	// Validate struct fields
	if err := validateLoginInput(req.Username, req.Password); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Struct fields are typed — operators cannot be injected
	filter := bson.M{
		"username": req.Username,
		"password": req.Password,
	}

	fmt.Printf("  [SAFE FILTER]: {username: %q, password: %q}\n", req.Username, req.Password)

	var result User
	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("query error: %w", err)
	}
	return &result, nil
}

// ============================================================
// TECHNIQUE 5: Safe Search with Typed Struct
// ============================================================

func validateSearchInput(req SearchRequest) error {
	if req.Username != "" {
		if len(req.Username) > 100 {
			return errors.New("username too long")
		}
		if strings.ContainsAny(req.Username, "{}[]$\"'`) {
			return errors.New("invalid characters in username")
		}
	}
	if req.Email != "" {
		if len(req.Email) > 200 {
			return errors.New("email too long")
		}
		if !validEmailChars.MatchString(req.Email) {
			return errors.New("invalid characters in email")
		}
	}
	if req.Role != "" {
		allowedRoles := map[string]bool{"user": true, "admin": true, "moderator": true}
		if !allowedRoles[req.Role] {
			return errors.New("invalid role")
		}
	}
	return nil
}

func safeSearchUsers(collection *mongo.Collection, ctx context.Context, req SearchRequest) ([]User, error) {
	if err := validateSearchInput(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	filter := bson.M{}
	if req.Username != "" {
		filter["username"] = req.Username
	}
	if req.Email != "" {
		filter["email"] = req.Email
	}
	if req.Role != "" {
		filter["role"] = req.Role
	}

	if len(filter) == 0 {
		return nil, errors.New("at least one search criterion is required")
	}

	fmt.Printf("  [SAFE FILTER]: %v\n", filter)

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}
	return users, nil
}

// ============================================================
// TECHNIQUE 6: Safe Regex Search
// ============================================================
// If you need regex search, escape user input first.

func safeRegexSearch(collection *mongo.Collection, ctx context.Context, pattern string) ([]User, error) {
	// Escape special regex characters
	escaped := regexp.QuoteMeta(pattern)

	// Optionally wrap in .* for partial match
	filter := bson.M{
		"username": bson.M{"$regex": escaped, "$options": "i"},
	}

	fmt.Printf("  [SAFE FILTER]: {username: {$regex: %q, $options: \"i\"}}\n", escaped)

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}
	return users, nil
}

// ============================================================
// SETUP
// ============================================================

func setupDatabase(collection *mongo.Collection, ctx context.Context) error {
	_ = collection.Drop(ctx)

	users := []interface{}{
		User{Username: "admin", Password: "SuperSecret123!", Email: "admin@company.com", Role: "admin"},
		User{Username: "alice", Password: "password123", Email: "alice@example.com", Role: "user"},
		User{Username: "bob", Password: "bobsecure", Email: "bob@example.com", Role: "user"},
		User{Username: "charlie", Password: "letmein", Email: "charlie@test.com", Role: "moderator"},
	}

	_, err := collection.InsertMany(ctx, users)
	if err != nil {
		return fmt.Errorf("insert error: %w", err)
	}

	fmt.Println("✓ Test database ready with 4 users")
	return nil
}

// ============================================================
// MAIN
// ============================================================

func main() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  NoSQL INJECTION PREVENTION — MongoDB")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v\n"+
			"Make sure MongoDB is running on localhost:27017", err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Failed to ping MongoDB: %v\n"+
			"Make sure MongoDB is running on localhost:27017", err)
	}

	fmt.Println("✓ Connected to MongoDB\n")

	collection := client.Database("security_demo").Collection("users")
	if err := setupDatabase(collection, ctx); err != nil {
		log.Fatalf("Setup error: %v", err)
	}

	// ─── Technique 1: Type Assertion ───────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 1: Type Assertion Validation")
	fmt.Println(strings.Repeat("-", 70))

	fmt.Println("\n  Safe login with string input:")
	user, err := safeLoginWithTypeAssertion(collection, ctx, "admin", "SuperSecret123!")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else if user != nil {
		fmt.Printf("  RESULT: Logged in as '%s' (role: %s)\n", user.Username, user.Role)
	}

	fmt.Println("\n  Injection attempt rejected:")
	_, err = safeLoginWithTypeAssertion(collection, ctx, bson.M{"$ne": ""}, bson.M{"$ne": ""})
	if err != nil {
		fmt.Printf("  RESULT: BLOCKED — %v\n", err)
	}

	// ─── Technique 2: Strict Types ─────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 2: Strict Type Enforcement")
	fmt.Println(strings.Repeat("-", 70))

	user, err = safeLoginWithStrictTypes(collection, ctx, "alice", "password123")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else if user != nil {
		fmt.Printf("  RESULT: Logged in as '%s'\n", user.Username)
	}

	// ─── Technique 3: Input Validation ─────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 3: Input Validation")
	fmt.Println(strings.Repeat("-", 70))

	fmt.Println("\n  Valid input:")
	user, err = safeLoginWithValidation(collection, ctx, "bob", "bobsecure")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else if user != nil {
		fmt.Printf("  RESULT: Logged in as '%s'\n", user.Username)
	}

	fmt.Println("\n  Malicious input rejected:")
	_, err = safeLoginWithValidation(collection, ctx, "admin{\"$ne\":\"\"}", "pass")
	if err != nil {
		fmt.Printf("  RESULT: BLOCKED — %v\n", err)
	}

	// ─── Technique 4: Struct-Based Query ───────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 4: Struct-Based Query (LoginRequest)")
	fmt.Println(strings.Repeat("-", 70))

	// Simulate JSON deserialization into struct
	req := LoginRequest{Username: "charlie", Password: "letmein"}

	user, err = safeLoginWithStruct(collection, ctx, req)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else if user != nil {
		fmt.Printf("  RESULT: Logged in as '%s' (role: %s)\n", user.Username, user.Role)
	}

	fmt.Println("\n  Even if attacker sends JSON with operators:")
	fmt.Println("  {\"username\": {\"$ne\": \"\"}, \"password\": {\"$ne\": \"\"}}")
	fmt.Println("  → Go struct deserialization IGNORES operators — they become empty strings")
	badReq := LoginRequest{} // Empty struct from invalid JSON
	_, err = safeLoginWithStruct(collection, ctx, badReq)
	if err != nil {
		fmt.Printf("  RESULT: BLOCKED — %v\n", err)
	}

	// ─── Technique 5: Safe Search ──────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 5: Safe Search with Typed Struct")
	fmt.Println(strings.Repeat("-", 70))

	searchReq := SearchRequest{Role: "admin"}
	users, err := safeSearchUsers(collection, ctx, searchReq)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else {
		fmt.Printf("  Found %d admin(s):\n", len(users))
		for _, u := range users {
			fmt.Printf("    → %s (%s)\n", u.Username, u.Email)
		}
	}

	// ─── Technique 6: Safe Regex ───────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  TECHNIQUE 6: Safe Regex Search")
	fmt.Println(strings.Repeat("-", 70))

	users, err = safeRegexSearch(collection, ctx, "ali")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else {
		fmt.Printf("  Found %d user(s) matching 'ali':\n", len(users))
		for _, u := range users {
			fmt.Printf("    → %s (%s)\n", u.Username, u.Email)
		}
	}

	// ─── Summary ───────────────────────────────────────────────
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("  PREVENTION SUMMARY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println(`
  ✅ Validate input types (type assertion for interface{})
  ✅ Use typed structs instead of bson.M for deserialization
  ✅ Validate input length, characters, and format
  ✅ Use allowlists for roles, columns, etc.
  ✅ Escape regex special characters
  ✅ Reject inputs containing MongoDB operators ($ne, $gt, $regex, etc.)
  ✅ Apply defense in depth — multiple validation layers`)
}
