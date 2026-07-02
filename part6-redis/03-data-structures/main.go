package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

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

	// Clean slate
	flushKeys(ctx, rdb)

	// ========================================
	// STRINGS
	// ========================================
	fmt.Println("========================================")
	fmt.Println("STRINGS")
	fmt.Println("========================================")

	// SET / GET
	rdb.Set(ctx, "str:hello", "world", 0)
	val, _ := rdb.Get(ctx, "str:hello").Result()
	fmt.Printf("GET str:hello = %s\n", val)

	// MSET / MGET
	rdb.MSet(ctx, "str:a", "1", "str:b", "2", "str:c", "3")
	vals, _ := rdb.MGet(ctx, "str:a", "str:b", "str:c").Result()
	fmt.Printf("MGET str:a,str:b,str:c = %v\n", vals)

	// APPEND
	rdb.Append(ctx, "str:hello", " go-redis")
	fmt.Printf("After APPEND: %s\n", rdb.Get(ctx, "str:hello").Val())

	// GETRANGE (0-based inclusive)
	rdb.Set(ctx, "str:alphabet", "abcdefghij", 0)
	substr, _ := rdb.GetRange(ctx, "str:alphabet", 2, 5).Result()
	fmt.Printf("GETRANGE str:alphabet 2..5 = %s\n", substr)

	// STRLEN
	length, _ := rdb.StrLen(ctx, "str:alphabet").Result()
	fmt.Printf("STRLEN str:alphabet = %d\n", length)

	// ========================================
	// LISTS
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("LISTS")
	fmt.Println("========================================")

	// LPUSH / RPUSH
	rdb.LPush(ctx, "list:tasks", "task3", "task2", "task1")
	rdb.RPush(ctx, "list:tasks", "task4", "task5")
	fmt.Printf("After LPUSH+RPUSH: %v\n", rdb.LRange(ctx, "list:tasks", 0, -1).Val())

	// LPOP / RPOP
	leftVal, _ := rdb.LPop(ctx, "list:tasks").Result()
	rightVal, _ := rdb.RPop(ctx, "list:tasks").Result()
	fmt.Printf("LPOP = %s, RPOP = %s\n", leftVal, rightVal)

	// LRANGE
	tasks := rdb.LRange(ctx, "list:tasks", 0, -1).Val()
	fmt.Printf("LRANGE 0 -1: %v\n", tasks)

	// LLEN
	length, _ = rdb.LLen(ctx, "list:tasks").Result()
	fmt.Printf("LLEN = %d\n", length)

	// LINDEX
	item, _ := rdb.LIndex(ctx, "list:tasks", 0).Result()
	fmt.Printf("LINDEX 0 = %s\n", item)

	// ========================================
	// SETS
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("SETS")
	fmt.Println("========================================")

	// SADD
	rdb.SAdd(ctx, "set:fruits", "apple", "banana", "cherry")
	rdb.SAdd(ctx, "set:colors", "red", "green", "blue", "apple")

	// SMEMBERS
	fmt.Printf("SMEMBERS set:fruits: %v\n", rdb.SMembers(ctx, "set:fruits").Val())

	// SCARD
	card, _ := rdb.SCard(ctx, "set:fruits").Result()
	fmt.Printf("SCARD set:fruits = %d\n", card)

	// SISMEMBER
	isMember, _ := rdb.SIsMember(ctx, "set:fruits", "banana").Result()
	fmt.Printf("SISMEMBER set:fruits banana = %v\n", isMember)

	// SREM
	rdb.SRem(ctx, "set:fruits", "banana")
	fmt.Printf("After SREM banana: %v\n", rdb.SMembers(ctx, "set:fruits").Val())

	// SINTER (intersection)
	rdb.SAdd(ctx, "set:a", "1", "2", "3")
	rdb.SAdd(ctx, "set:b", "2", "3", "4")
	inter := rdb.SInter(ctx, "set:a", "set:b").Val()
	fmt.Printf("SINTER set:a set:b = %v\n", inter)

	// SUNION
	union := rdb.SUnion(ctx, "set:a", "set:b").Val()
	fmt.Printf("SUNION set:a set:b = %v\n", union)

	// ========================================
	// SORTED SETS
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("SORTED SETS")
	fmt.Println("========================================")

	// ZADD
	rdb.ZAdd(ctx, "zset:leaderboard",
		redis.Z{Score: 100, Member: "player1"},
		redis.Z{Score: 85, Member: "player2"},
		redis.Z{Score: 92, Member: "player3"},
		redis.Z{Score: 78, Member: "player4"},
	)

	// ZRANGE (with scores)
	rankings := rdb.ZRangeWithScores(ctx, "zset:leaderboard", 0, -1).Val()
	fmt.Println("Leaderboard (ascending):")
	for i, z := range rankings {
		fmt.Printf("  %d. %s = %.0f\n", i+1, z.Member, z.Score)
	}

	// ZRANGE descending (using REVRANGE)
	descRankings := rdb.ZRevRangeWithScores(ctx, "zset:leaderboard", 0, -1).Val()
	fmt.Println("Leaderboard (descending):")
	for i, z := range descRankings {
		fmt.Printf("  %d. %s = %.0f\n", i+1, z.Member, z.Score)
	}

	// ZRANK (0-based)
	rank, _ := rdb.ZRank(ctx, "zset:leaderboard", "player3").Result()
	fmt.Printf("ZRANK player3 = %d\n", rank)

	// ZSCORE
	score, _ := rdb.ZScore(ctx, "zset:leaderboard", "player2").Result()
	fmt.Printf("ZSCORE player2 = %.0f\n", score)

	// ZRANGEBYSCORE
	rangeResult := rdb.ZRangeByScore(ctx, "zset:leaderboard", &redis.ZRangeBy{
		Min: "80",
		Max: "100",
	}).Val()
	fmt.Printf("ZRANGEBYSCORE 80..100 = %v\n", rangeResult)

	// ========================================
	// HASHES
	// ========================================
	fmt.Println("\n========================================")
	fmt.Println("HASHES")
	fmt.Println("========================================")

	// HSET
	rdb.HSet(ctx, "hash:user:1",
		"name", "Alice",
		"email", "alice@example.com",
		"age", "30",
	)

	// HGET
	name, _ := rdb.HGet(ctx, "hash:user:1", "name").Result()
	fmt.Printf("HGET hash:user:1 name = %s\n", name)

	// HGETALL
	allFields := rdb.HGetAll(ctx, "hash:user:1").Val()
	fmt.Printf("HGETALL hash:user:1: %v\n", allFields)

	// HEXISTS
	exists, _ := rdb.HExists(ctx, "hash:user:1", "email").Result()
	fmt.Printf("HEXISTS hash:user:1 email = %v\n", exists)

	// HDEL
	rdb.HDel(ctx, "hash:user:1", "email")
	fmt.Printf("After HDEL email: %v\n", rdb.HGetAll(ctx, "hash:user:1").Val())

	// HINCRBY
	rdb.HIncrBy(ctx, "hash:user:1", "age", 1)
	fmt.Printf("HINCRBY age +1: %s\n", rdb.HGet(ctx, "hash:user:1", "age").Val())

	// Cleanup
	flushKeys(ctx, rdb)

	fmt.Println("\nAll data structure examples completed!")
}

func flushKeys(ctx context.Context, rdb *redis.Client) {
	rdb.Del(ctx,
		"str:hello", "str:a", "str:b", "str:c", "str:alphabet",
		"list:tasks",
		"set:fruits", "set:colors", "set:a", "set:b",
		"zset:leaderboard",
		"hash:user:1",
	)
}
