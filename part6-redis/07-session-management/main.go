package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Session represents a user session
type Session struct {
	SessionID string    `json:"session_id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
}

// SessionStore manages Redis-backed sessions
type SessionStore struct {
	rdb        *redis.Client
	prefix     string
	defaultTTL time.Duration
}

func NewSessionStore(rdb *redis.Client) *SessionStore {
	return &SessionStore{
		rdb:        rdb,
		prefix:     "session:",
		defaultTTL: 30 * time.Minute,
	}
}

func (s *SessionStore) sessionKey(id string) string {
	return s.prefix + id
}

// Create generates a new session and stores it in Redis
func (s *SessionStore) Create(ctx context.Context, userID int, username, role, ip, ua string) (*Session, error) {
	sessionID := generateSessionID()
	now := time.Now()

	sess := &Session{
		SessionID: sessionID,
		UserID:    userID,
		Username:  username,
		Role:      role,
		CreatedAt: now,
		ExpiresAt: now.Add(s.defaultTTL),
		IPAddress: ip,
		UserAgent: ua,
	}

	data, err := json.Marshal(sess)
	if err != nil {
		return nil, fmt.Errorf("marshal session: %w", err)
	}

	key := s.sessionKey(sessionID)
	err = s.rdb.Set(ctx, key, data, s.defaultTTL).Err()
	if err != nil {
		return nil, fmt.Errorf("store session: %w", err)
	}

	return sess, nil
}

// Get retrieves a session by ID
func (s *SessionStore) Get(ctx context.Context, sessionID string) (*Session, error) {
	key := s.sessionKey(sessionID)
	data, err := s.rdb.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("session not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, fmt.Errorf("unmarshal session: %w", err)
	}

	return &sess, nil
}

// Delete removes a session (logout)
func (s *SessionStore) Delete(ctx context.Context, sessionID string) error {
	key := s.sessionKey(sessionID)
	deleted, err := s.rdb.Del(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if deleted == 0 {
		return fmt.Errorf("session not found")
	}
	return nil
}

// Refresh extends the session TTL (sliding expiration)
func (s *SessionStore) Refresh(ctx context.Context, sessionID string) error {
	key := s.sessionKey(sessionID)
	exists, err := s.rdb.Exists(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("check session: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("session not found or expired")
	}

	return s.rdb.Expire(ctx, key, s.defaultTTL).Err()
}

// GetAllSessions returns all active sessions for a user
func (s *SessionStore) GetAllSessions(ctx context.Context, userID int) ([]*Session, error) {
	pattern := s.prefix + "*"
	var sessions []*Session

	iter := s.rdb.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		data, err := s.rdb.Get(ctx, iter.Val()).Bytes()
		if err != nil {
			continue
		}

		var sess Session
		if err := json.Unmarshal(data, &sess); err != nil {
			continue
		}

		if sess.UserID == userID {
			sessions = append(sessions, &sess)
		}
	}

	return sessions, iter.Err()
}

// InvalidateAllUserSessions removes all sessions for a user (force logout everywhere)
func (s *SessionStore) InvalidateAllUserSessions(ctx context.Context, userID int) (int64, error) {
	sessions, err := s.GetAllSessions(ctx, userID)
	if err != nil {
		return 0, err
	}

	var count int64
	for _, sess := range sessions {
		if err := s.Delete(ctx, sess.SessionID); err == nil {
			count++
		}
	}
	return count, nil
}

func generateSessionID() string {
	b := make([]byte, 32)
	for i := range b {
		b[i] = "0123456789abcdef"[time.Now().UnixNano()%16]
		time.Sleep(1)
	}
	return fmt.Sprintf("%x", b)
}

// ========================================
// Middleware Concept
// ========================================

type AuthContext struct {
	Session *Session
}

// Simulated middleware that checks session
func SessionMiddleware(store *SessionStore, sessionID string) (*AuthContext, error) {
	ctx := context.Background()

	sess, err := store.Get(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %w", err)
	}

	// Check if expired
	if time.Now().After(sess.ExpiresAt) {
		store.Delete(ctx, sessionID)
		return nil, fmt.Errorf("session expired")
	}

	// Refresh on access (sliding expiration)
	store.Refresh(ctx, sessionID)

	return &AuthContext{Session: sess}, nil
}

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis not available: %v\n", err)
		return
	}

	store := NewSessionStore(rdb)

	// Clean up any existing test sessions
	rdb.Del(ctx, "session:test-session-1", "session:test-session-2", "session:test-session-3")

	// ========================================
	// 1. Create Session (Login)
	// ========================================
	fmt.Println("========================================")
	fmt.Println("1. CREATE SESSION (LOGIN)")
	fmt.Println("========================================")

	sess, err := store.Create(ctx, 1001, "alice", "admin", "192.168.1.100", "Mozilla/5.0")
	if err != nil {
		fmt.Printf("Create session error: %v\n", err)
		return
	}
	fmt.Printf("Session created:\n")
	fmt.Printf("  ID: %s\n", sess.SessionID)
	fmt.Printf("  User: %s (ID: %d)\n", sess.Username, sess.UserID)
	fmt.Printf("  Role: %s\n", sess.Role)
	fmt.Printf("  Expires: %v\n", sess.ExpiresAt.Format(time.RFC3339))

	// ========================================
	// 2. Get Session (Authentication check)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("2. GET SESSION (AUTH CHECK)")
	fmt.Println("========================================")

	retrieved, err := store.Get(ctx, sess.SessionID)
	if err != nil {
		fmt.Printf("Get session error: %v\n", err)
		return
	}
	fmt.Printf("Retrieved session for: %s (role: %s)\n", retrieved.Username, retrieved.Role)

	// ========================================
	// 3. Refresh Session (Sliding expiration)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("3. REFRESH SESSION")
	fmt.Println("========================================")

	ttlBefore, _ := rdb.TTL(ctx, "session:"+sess.SessionID).Result()
	fmt.Printf("TTL before refresh: %v\n", ttlBefore)

	err = store.Refresh(ctx, sess.SessionID)
	if err != nil {
		fmt.Printf("Refresh error: %v\n", err)
		return
	}

	ttlAfter, _ := rdb.TTL(ctx, "session:"+sess.SessionID).Result()
	fmt.Printf("TTL after refresh:  %v\n", ttlAfter)

	// ========================================
	// 4. Session Middleware
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("4. SESSION MIDDLEWARE PATTERN")
	fmt.Println("========================================")

	authCtx, err := SessionMiddleware(store, sess.SessionID)
	if err != nil {
		fmt.Printf("Middleware error: %v\n", err)
		return
	}
	fmt.Printf("Middleware: User %s authenticated (role: %s)\n",
		authCtx.Session.Username, authCtx.Session.Role)

	// Try with invalid session
	_, err = SessionMiddleware(store, "invalid-session-id")
	fmt.Printf("Middleware with bad session: %v\n", err)

	// ========================================
	// 5. Multiple Sessions
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("5. MULTIPLE SESSIONS")
	fmt.Println("========================================")

	sess2, _ := store.Create(ctx, 1001, "alice", "admin", "192.168.1.101", "Chrome/120")
	sess3, _ := store.Create(ctx, 1002, "bob", "user", "10.0.0.5", "Safari/17")
	_ = sess2
	_ = sess3

	sessions, _ := store.GetAllSessions(ctx, 1001)
	fmt.Printf("Active sessions for alice (ID 1001): %d\n", len(sessions))
	for _, s := range sessions {
		fmt.Printf("  Session %s from %s\n", s.SessionID[:8]+"...", s.IPAddress)
	}

	// ========================================
	// 6. Delete Session (Logout)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("6. DELETE SESSION (LOGOUT)")
	fmt.Println("========================================")

	err = store.Delete(ctx, sess.SessionID)
	if err != nil {
		fmt.Printf("Delete error: %v\n", err)
		return
	}
	fmt.Printf("Session %s deleted (user logged out)\n", sess.SessionID[:8]+"...")

	_, err = store.Get(ctx, sess.SessionID)
	fmt.Printf("Get after delete: %v\n", err)

	// ========================================
	// 7. Invalidate All Sessions (Force Logout)
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("7. INVALIDATE ALL USER SESSIONS")
	fmt.Println("========================================")

	// Create some sessions for alice
	store.Create(ctx, 1001, "alice", "admin", "192.168.1.100", "Chrome")
	store.Create(ctx, 1001, "alice", "admin", "192.168.1.101", "Firefox")
	store.Create(ctx, 1001, "alice", "admin", "10.0.0.1", "Safari")

	sessions, _ = store.GetAllSessions(ctx, 1001)
	fmt.Printf("Before invalidation: %d sessions for alice\n", len(sessions))

	deleted, _ := store.InvalidateAllUserSessions(ctx, 1001)
	fmt.Printf("Invalidated %d sessions\n", deleted)

	sessions, _ = store.GetAllSessions(ctx, 1001)
	fmt.Printf("After invalidation:  %d sessions for alice\n", len(sessions))

	// Clean up bob's session
	store.InvalidateAllUserSessions(ctx, 1002)

	fmt.Println("\nSession management examples completed!")
}
