package issuecache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/redis/go-redis/v9"
)

type IssueRedisCache struct {
	client *redis.Client
}

func NewIssueRedisCache(redisClient *redis.Client) *IssueRedisCache {
	if redisClient == nil {
		panic("redisClient is nil in NewissueRedisCache")
	}
	return &IssueRedisCache{
		client: redisClient,
	}
}

const (
	issueCacheKeyPrefix = "issue:"
	defaultTTL          = 24 * time.Hour
)

func (c *IssueRedisCache) SetIssue(ctx context.Context, iss *issuepb.Issue) error {
	key := issueCacheKeyPrefix + iss.IssueId
	data, err := json.Marshal(iss)
	if err != nil {
		log.Printf("[REDIS ERROR] failed to marshal issue %s : %v", iss.IssueId, err)
		return fmt.Errorf("failed to marshal issue: %w", err)
	}

	err = c.client.Set(ctx, key, data, defaultTTL).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] failed to set the issue %s in cache: %v", iss.IssueId, err)
		return fmt.Errorf("failed to set the issue: %w", err)
	}
	log.Printf("[REDIS SET] Cached issues %s with TTL %v", iss.IssueId, defaultTTL)
	return nil
}

func (c *IssueRedisCache) GetIssueByID(ctx context.Context, id string) (*issuepb.Issue, error) {
	key := issueCacheKeyPrefix + id
	data, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			log.Printf("[REDIS MISS] issue id: %s", id)
			return nil, nil
		}
		log.Printf("[REDIS ERROR] failed to get issue %s from cache: %v", id, err)
		return nil, fmt.Errorf("failed to get issue from cache: %w", err)
	}
	var issue issuepb.Issue
	err = json.Unmarshal([]byte(data), &issue)
	if err != nil {
		log.Printf("[REDIS ERROR] failed to unmarshal cached issue %s: %v", id, err)
		return nil, fmt.Errorf("failed to unmarshal cached issue: %w", err)
	}
	log.Printf("[REDIS HIT] IssueID: %s", id)

	return &issue, nil
}

func (c *IssueRedisCache) DeleteIssue(ctx context.Context, id string) error {
	key := issueCacheKeyPrefix + id
	err := c.client.Del(ctx, key).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] failed to delete issue %s from cache: %v", id, err)
		return fmt.Errorf("failed to delete issue from cache: %w", err)
	}
	log.Printf("[REDIS DELETE] deleted issue %s from cache", id)
	return nil
}
