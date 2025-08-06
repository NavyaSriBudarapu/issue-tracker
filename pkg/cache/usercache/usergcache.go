package usercache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	gcacheinterface "git.epam.com/go-language-global-mentoring-program/pkg/cache/gcache"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/bluele/gcache"
)

type GCacheUserCache struct {
	// cache gcache.Cache
	cache gcacheinterface.GCache
}

func NewGCacheUserCache(size int, ttl time.Duration) *GCacheUserCache {
	return &GCacheUserCache{
		cache: gcache.New(size).LRU().Expiration(ttl).Build(),
	}
}

func (c *GCacheUserCache) SetUser(ctx context.Context, user *userpb.User) error {
	//converting the struct to the json using the Marshal
	data, err := json.Marshal(user)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to marshal user %s: %v", user.UserId, err)
		return err
	}

	//saving the data into the cache
	err = c.cache.Set(user.UserId, data)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to set user %s: %v", user.UserId, err)
		return err
	}

	log.Printf("[GCache SET] Cached user %s with TTL %v", user.UserId, 24*time.Hour)
	return nil
}

func (c *GCacheUserCache) GetUserByID(ctx context.Context, id string) (*userpb.User, error) {
	value, err := c.cache.Get(id)
	if err != nil {
		log.Printf("[GCache MISS] UserID: %s, error: %v", id, err)
		return nil, nil
	}

	//It tries to convert the value (interface{}) to a []byte.
	// This is necessary because we store the marshaled JSON in the cache, and now we need to decode it.
	bytes, ok := value.([]byte)
	if !ok {
		log.Printf("[GCache TYPE MISMATCH] UserID: %s, stored value is not []byte", id)
		return nil, nil
	}

	var user userpb.User
	// Tries to unmarshal the JSON bytes into the user object: converts the json object to struct
	if err := json.Unmarshal(bytes, &user); err != nil {
		log.Printf("[GCache UNMARSHAL ERROR] UserID: %s, error: %v", id, err)
		return nil, err
	}

	log.Printf("[GCache HIT] UserID: %s, FirstName: %s, LastName: %s, Email: %s\n", id, user.FirstName, user.LastName, user.EmailAddress)
	return &user, nil
}

func (c *GCacheUserCache) DeleteUser(ctx context.Context, userID string) error {
	c.cache.Remove(userID)
	log.Printf("[GCache DELETE] Removed user %s from cache", userID)
	return nil
}
