package issuecache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	gcacheinterface "git.epam.com/go-language-global-mentoring-program/pkg/cache/gcache"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/bluele/gcache"
)

type GCacheIssueCache struct {
	cache gcacheinterface.GCache
}

func NewGCacheIssueCache(size int, ttl time.Duration) *GCacheIssueCache {
	return &GCacheIssueCache{
		cache: gcache.New(size).LRU().Expiration(ttl).Build(),
	}
}

func (c *GCacheIssueCache) SetIssue(ctx context.Context, iss *issuepb.Issue) error {
	data, err := json.Marshal(iss)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to marshal issue %s: %v", iss.IssueId, err)
		return err
	}

	err = c.cache.Set(iss.IssueId, data)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to set issue %s: %v", iss.IssueId, err)
		return err
	}

	log.Printf("[GCache SET] Cached issue %s with TTL %v", iss.IssueId, 24*time.Hour)
	return nil
}

func (c *GCacheIssueCache) GetIssueByID(ctx context.Context, id string) (*issuepb.Issue, error) {
	value, err := c.cache.Get(id)
	if err != nil {
		log.Printf("[GCache MISS] issueID: %s, error: %v", id, err)
		return nil, nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		log.Printf("[GCache TYPE MISMATCH] issueID: %s, stored value is not []byte", id)
		return nil, nil
	}

	var issue issuepb.Issue
	err = json.Unmarshal(bytes, &issue)
	if err != nil {
		log.Printf("[GCache UNMARSHAL ERROR] issueID: %s, error: %v", id, err)
		return nil, err
	}

	log.Printf("[GCache HIT] IssueID: %s\n", id)
	return &issue, nil
}

func (c *GCacheIssueCache) DeleteIssue(ctx context.Context, id string) error {
	_ = c.cache.Remove(id)
	log.Printf("[GCache DELETE] Removed issue %s from cache", id)
	return nil
}
