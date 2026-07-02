// Redis Injection & Command Safety
//
// Redis injection occurs when user input is used to construct Redis
// commands or Lua scripts. Unlike SQL, Redis uses a simpler protocol
// but is still vulnerable to command injection through string building.

package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ============================================================
// VULNERABLE FUNCTIONS — NEVER USE IN PRODUCTION
// ============================================================

// vulnerableSetCommand builds a command by concatenating user input.
// An attacker can inject additional Redis commands by including
// newline characters (\r\n) which separate Redis protocol commands.
//
// VULNERABLE PAYLOAD:
//   Input: "user1\r\nSET admin_access true\r\n"
//   This sends THREE commands:
//     1. SET user:user1 value
//     2. SET admin_access true     ← injected!
//     3. (garbage)
func vulnerableSetCommand(ctx context.Context, rdb *redis.Client, userInput string) error {
	// ⚠️ DANGEROUS: Building command string with user input!
	cmd := "SET user:" + userInput + " value"

	fmt.Printf("  [VULNERABLE CMD]: %s\n", cmd)

	// Execute raw command — vulnerable to injection
	return rdb.Do(ctx, cmd).Err()
}

// vulnerableGetCommand builds a GET command with user input.
// An attacker can inject a DEL command to delete data.
//
// VULNERABLE PAYLOAD:
//   Input: "user1\r\nDEL important_key\r\n"
//   Commands sent:
//     1. GET user:user1
//     2. DEL important_key          ← injected!
func vulnerableGetCommand(ctx context.Context, rdb *redis.Client, userInput string) string {
	// ⚠️ DANGEROUS: User input in command string
	cmd := "GET user:" + userInput

	fmt.Printf("  [VULNERABLE CMD]: %s\n", cmd)

	result, err := rdb.Do(ctx, cmd).Result()
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	return fmt.Sprintf("%v", result)
}

// vulnerableLuaScript builds a Lua script with string concatenation.
// This is dangerous because user input becomes part of the script logic.
//
// VULNERABLE PAYLOAD:
//   Input: "user1')\r\nredis.call('DEL', 'important_key')\r\n--"
//   Script becomes:
//     return redis.call('get', 'user1')
//     redis.call('DEL', 'important_key')  ← injected!
//     --')
func vulnerableLuaScript(ctx context.Context, rdb *redis.Client, userInput string) interface{} {
	// ⚠️ DANGEROUS: User input concatenated into Lua script!
	script := "return redis.call('get', '" + userInput + "')"

	fmt.Printf("  [VULNERABLE LUA]: %s\n", script)

	result, err := rdb.Eval(ctx, script, nil).Result()
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	return result
}

// ============================================================
// SAFE FUNCTIONS — The Right Way
// ============================================================

// safeSetCommand uses Redis's structured command interface.
// User input is passed as a separate argument — never part of the command.
func safeSetCommand(ctx context.Context, rdb *redis.Client, key, value string) error {
	// SAFE: key and value are separate parameters
	// The Redis client handles protocol encoding
	err := rdb.Set(ctx, "user:"+key, value, 0).Err()

	fmt.Printf("  [SAFE CMD]: SET user:%s %s (using structured Set)\n", key, value)

	return err
}

// safeGetCommand uses Redis's structured command interface.
func safeGetCommand(ctx context.Context, rdb *redis.Client, key string) string {
	// SAFE: key is passed as a parameter
	result, err := rdb.Get(ctx, "user:"+key).Result()

	fmt.Printf("  [SAFE CMD]: GET user:%s (using structured Get)\n", key)

	if err != nil {
		if err == redis.Nil {
			return "(nil)"
		}
		return fmt.Sprintf("error: %v", err)
	}
	return result
}

// safeLuaScript uses ARGV parameters instead of string concatenation.
// User input is passed as arguments — the script template is fixed.
func safeLuaScript(ctx context.Context, rdb *redis.Client, userInput string) interface{} {
	// SAFE: ARGV[1] is a placeholder for the user value
	// The script template is fixed — user input cannot change it
	script := "return redis.call('get', ARGV[1])"

	fmt.Printf("  [SAFE LUA]: %s (user input passed as ARGV[1])\n", script)

	result, err := rdb.Eval(ctx, script, nil, userInput).Result()
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	return result
}

// safeLuaScriptMulti uses multiple ARGV parameters safely.
func safeLuaScriptMulti(ctx context.Context, rdb *redis.Client, key, field, value string) interface{} {
	// SAFE: All user inputs passed as ARGV parameters
	script := `
		local existing = redis.call('hget', KEYS[1], ARGV[1])
		if existing then
			return redis.call('hset', KEYS[1], ARGV[1], ARGV[2])
		else
			return redis.call('hsetnx', KEYS[1], ARGV[1], ARGV[2])
		end
	`

	fmt.Printf("  [SAFE LUA]: Multi-parameter script with KEYS[1] and ARGV[1..2]\n")

	result, err := rdb.Eval(ctx, script, []string{"user:" + key}, field, value).Result()
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	return result
}

// safeHashSet uses structured HSET command.
func safeHashSet(ctx context.Context, rdb *redis.Client, key, field, value string) error {
	// SAFE: Using typed Hash operations
	err := rdb.HSet(ctx, "user:"+key, field, value).Err()

	fmt.Printf("  [SAFE CMD]: HSET user:%s %s %s\n", key, field, value)

	return err
}

// safeHashGet uses structured HGET command.
func safeHashGet(ctx context.Context, rdb *redis.Client, key, field string) string {
	result, err := rdb.HGet(ctx, "user:"+key, field).Result()

	fmt.Printf("  [SAFE CMD]: HGET user:%s %s\n", key, field)

	if err != nil {
		if err == redis.Nil {
			return "(nil)"
		}
		return fmt.Sprintf("error: %v", err)
	}
	return result
}

// ============================================================
// ATTACK DEMONSTRATIONS
// ============================================================

func demonstrateAttacks(ctx context.Context, rdb *redis.Client) {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  REDIS INJECTION ATTACK DEMONSTRATIONS")
	fmt.Println(strings.Repeat("=", 70))

	// ─── ATTACK 1: Command Injection via SET ───────────────────
	fmt.Println("\n--- ATTACK 1: Command Injection via SET ---")
	fmt.Println("  Attacker enters: user1\\r\\nSET admin_access true\\r\\n")
	fmt.Println("  This injects a SET command to grant admin access")

	// Simulate injection (we show it but don't execute the injected part)
	fmt.Println("  [Demonstration — showing what WOULD happen:]")
	fmt.Println("  Commands sent:")
	fmt.Println("    1. SET user:user1 value")
	fmt.Println("    2. SET admin_access true    ← INJECTED!")
	fmt.Println("    3. (protocol garbage)")

	// ─── ATTACK 2: Command Injection via GET ───────────────────
	fmt.Println("\n--- ATTACK 2: Data Destruction via GET ---")
	fmt.Println("  Attacker enters: user1\\r\\nDEL secret_key\\r\\n")
	fmt.Println("  This injects a DEL command to destroy data")

	fmt.Println("  [Demonstration — showing what WOULD happen:]")
	fmt.Println("  Commands sent:")
	fmt.Println("    1. GET user:user1")
	fmt.Println("    2. DEL secret_key            ← INJECTED!")
	fmt.Println("    3. (protocol garbage)")

	// ─── ATTACK 3: Lua Script Injection ────────────────────────
	fmt.Println("\n--- ATTACK 3: Lua Script Injection ---")
	fmt.Println("  Attacker enters: user1')\\r\\nredis.call('DEL', 'all_keys')\\r\\n--")
	fmt.Println("  Script becomes:")
	fmt.Println("    return redis.call('get', 'user1')")
	fmt.Println("    redis.call('DEL', 'all_keys')  ← INJECTED!")
	fmt.Println("    --')")

	// ─── ATTACK 4: Key Prefix Bypass ───────────────────────────
	fmt.Println("\n--- ATTACK 4: Key Prefix Bypass ---")
	fmt.Println("  Attacker enters: admin*")
	fmt.Println("  If used with KEYS command: KEYS user:admin*")
	fmt.Println("  Matches ALL keys starting with 'user:admin'")
	fmt.Println("  → Reveals admin data, session tokens, etc.")

	fmt.Println("\n  [Showing structured command prevents this:]")
	// SAFE: Even with glob patterns, structured commands handle it properly
	result, err := rdb.Get(ctx, "user:admin*").Result()
	if err != nil {
		fmt.Printf("  Result: %v (key doesn't exist — safe)\n", result)
	} else {
		fmt.Printf("  Result: %s\n", result)
	}
}

// ============================================================
// DEMONSTRATE SAFE COMMANDS
// ============================================================

func demonstrateSafeCommands(ctx context.Context, rdb *redis.Client) {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  SAFE REDIS COMMANDS")
	fmt.Println(strings.Repeat("=", 70))

	// Clean up
	_ = rdb.Del(ctx, "user:alice", "user:bob", "user:charlie", "user:admin")

	// ─── Safe SET/GET ──────────────────────────────────────────
	fmt.Println("\n--- Safe SET/GET (structured commands) ---")

	safeSetCommand(ctx, rdb, "alice", "data123")
	safeSetCommand(ctx, rdb, "bob", "data456")
	safeSetCommand(ctx, rdb, "charlie", "data789")

	fmt.Println()
	result := safeGetCommand(ctx, rdb, "alice")
	fmt.Printf("  GET user:alice = %s\n", result)

	// ─── Safe Lua Script ───────────────────────────────────────
	fmt.Println("\n--- Safe Lua Script (ARGV parameters) ---")

	result = safeLuaScript(ctx, rdb, "bob")
	fmt.Printf("  Lua result for 'bob': %v\n", result)

	// ─── Safe Hash Operations ──────────────────────────────────
	fmt.Println("\n--- Safe Hash Operations ---")

	safeHashSet(ctx, rdb, "charlie", "email", "charlie@example.com")
	safeHashSet(ctx, rdb, "charlie", "role", "admin")

	email := safeHashGet(ctx, rdb, "charlie", "email")
	role := safeHashGet(ctx, rdb, "charlie", "role")
	fmt.Printf("  charlie's email: %s, role: %s\n", email, role)

	// ─── Safe Lua with Hash ────────────────────────────────────
	fmt.Println("\n--- Safe Lua Script with Hash ---")

	result = safeLuaScriptMulti(ctx, rdb, "alice", "score", "100")
	fmt.Printf("  Lua hash result: %v\n", result)

	// Cleanup
	_ = rdb.Del(ctx, "user:alice", "user:bob", "user:charlie")
}

// ============================================================
// INPUT VALIDATION FOR REDIS
// ============================================================

// validateRedisKey ensures the key is safe for Redis operations.
func validateRedisKey(key string) error {
	if len(key) == 0 {
		return fmt.Errorf("key must not be empty")
	}
	if len(key) > 512 {
		return fmt.Errorf("key too long (max 512 bytes)")
	}
	// Reject keys with control characters (including \r\n used for injection)
	for _, r := range key {
		if r < 32 || r == 127 {
			return fmt.Errorf("key contains invalid control character")
		}
	}
	// Reject keys with glob patterns that could match unintended keys
	if strings.ContainsAny(key, "*?[]") {
		return fmt.Errorf("key contains glob pattern characters")
	}
	return nil
}

// validateRedisValue ensures the value is safe.
func validateRedisValue(value string) error {
	if len(value) > 512*1024*1024 { // 512MB Redis limit
		return fmt.Errorf("value too large")
	}
	return nil
}

func demonstrateInputValidation() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  INPUT VALIDATION FOR REDIS")
	fmt.Println(strings.Repeat("=", 70))

	testKeys := []string{
		"valid_key",
		"key\r\nSET hacked true",
		"key*",
		"key?",
		"",
		string([]byte{0, 1, 2}), // control chars
	}

	for _, key := range testKeys {
		err := validateRedisKey(key)
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ REJECTED: %v", err)
		}
		fmt.Printf("  Key: %-30q → %s\n", key, status)
	}
}

// ============================================================
// MAIN
// ============================================================

func main() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  REDIS INJECTION & COMMAND SAFETY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	// Connect to Redis
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v\n"+
			"Make sure Redis is running on localhost:6379", err)
	}

	fmt.Println("✓ Connected to Redis\n")

	// Run demonstrations
	demonstrateAttacks(ctx, rdb)
	fmt.Println()
	demonstrateSafeCommands(ctx, rdb)
	fmt.Println()
	demonstrateInputValidation()

	// Summary
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("  PREVENTION SUMMARY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println(`
  ✅ Use structured commands (Set, Get, HSet) instead of Do()
  ✅ Never concatenate user input into command strings
  ✅ Use ARGV/KEYS in Lua scripts, never string concatenation
  ✅ Validate keys for control characters and glob patterns
  ✅ Validate value lengths and content
  ✅ Use separate parameters for each piece of data
  ✅ Monitor Redis logs for suspicious command patterns`)
}
