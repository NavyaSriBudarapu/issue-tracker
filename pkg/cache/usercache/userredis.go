package usercache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/redis/go-redis/v9"
)

type UserRedisCache struct {
	client *redis.Client
}

func NewUserRedisCache(redisClient *redis.Client) *UserRedisCache {
	if redisClient == nil {
		panic("redisClient is nil in NewUserRedisCache")
	}
	return &UserRedisCache{
		client: redisClient, 
	}
}

const (
	userCacheKeyPrefix = "user:"
	defaultTTL         = 24 * time.Hour // TTL for cache entries
)

// Cache user data in Redis
func (c *UserRedisCache) SetUser(ctx context.Context, user *userpb.User) error {
	key := userCacheKeyPrefix + user.UserId

	//converting the struct to the json using the Marshal
	data, err := json.Marshal(user)
	if err != nil {
		log.Printf("[REDIS ERROR] Failed to marshal user %s: %v", user.UserId, err)
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	//saving the data into the cache
	err = c.client.Set(ctx, key, data, defaultTTL).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] Failed to set user %s in cache: %v", user.UserId, err)
		return fmt.Errorf("failed to cache user: %w", err)
	}
	log.Printf("[REDIS SET] Cached user %s with TTL %v", user.UserId, defaultTTL)
	return nil
}

// Retrieve user from Redis
func (c *UserRedisCache) GetUserByID(ctx context.Context, userID string) (*userpb.User, error) {
	key := userCacheKeyPrefix + userID
	data, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			log.Printf("[REDIS MISS] UserID: %s", userID)
			return nil, nil // Cache miss
		}
		log.Printf("[REDIS ERROR] Failed to get user %s from cache: %v", userID, err)
		return nil, fmt.Errorf("failed to get user from cache: %w", err)
	}

	var user userpb.User
	err = json.Unmarshal([]byte(data), &user)
	if err != nil {
		log.Printf("[REDIS ERROR] Failed to unmarshal cached user %s: %v", userID, err)
		return nil, fmt.Errorf("failed to unmarshal cached user: %w", err)
	}

	log.Printf("[REDIS HIT] UserID: %s, FirstName: %s, LastName: %s, Email: %s", userID, user.FirstName, user.LastName, user.EmailAddress)
	return &user, nil
}

// Delete user from Redis cache
func (c *UserRedisCache) DeleteUser(ctx context.Context, userID string) error {
	key := userCacheKeyPrefix + userID
	err := c.client.Del(ctx, key).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] Failed to delete user %s from cache: %v", userID, err)
		return fmt.Errorf("failed to delete user from cache: %w", err)
	}
	log.Printf("[REDIS DELETE] Deleted user %s from cache", userID)
	return nil
}
