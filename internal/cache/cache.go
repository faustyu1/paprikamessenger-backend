package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client
var ctx = context.Background()

func Init() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		// Redis is optional, skip if not configured
		fmt.Println("Redis not configured, caching disabled")
		return
	}

	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		fmt.Printf("Warning: Failed to parse REDIS_URL: %v\n", err)
		return
	}

	Client = redis.NewClient(opt)
	
	// Test connection
	_, err = Client.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Warning: Failed to connect to Redis: %v\n", err)
		Client = nil
		return
	}
	
	fmt.Println("Redis cache connected")
}

// Get retrieves a value from cache
func Get(key string, dest interface{}) error {
	if Client == nil {
		return fmt.Errorf("cache not available")
	}
	
	val, err := Client.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	
	return json.Unmarshal([]byte(val), dest)
}

// Set stores a value in cache with TTL
func Set(key string, value interface{}, ttl time.Duration) error {
	if Client == nil {
		return nil // Silently skip if cache not available
	}
	
	json, err := json.Marshal(value)
	if err != nil {
		return err
	}
	
	return Client.Set(ctx, key, json, ttl).Err()
}

// Delete removes a key from cache
func Delete(key string) error {
	if Client == nil {
		return nil
	}
	
	return Client.Del(ctx, key).Err()
}

// DeletePattern deletes all keys matching a pattern
func DeletePattern(pattern string) error {
	if Client == nil {
		return nil
	}
	
	iter := Client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		Client.Del(ctx, iter.Val())
	}
	
	return iter.Err()
}
