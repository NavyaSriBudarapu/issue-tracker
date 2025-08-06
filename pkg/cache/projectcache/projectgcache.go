package projectcache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	gcacheinterface "git.epam.com/go-language-global-mentoring-program/pkg/cache/gcache"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/bluele/gcache"
)

type GCacheProjectCache struct {
	cache gcacheinterface.GCache
}

func NewGCacheProjectCache(size int, ttl time.Duration) *GCacheProjectCache {
	return &GCacheProjectCache{
		cache: gcache.New(size).
			LRU().
			Expiration(ttl).
			Build(),
	}
}

func (c *GCacheProjectCache) SetProject(ctx context.Context, project *projectpb.Project) error {
	//converting the struct to the json using the marshal
	data, err := json.Marshal(project)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to marshal project %s: %v", project.ProjectId, err)
		return err
	}

	//saving the data into the cache
	err = c.cache.Set(project.ProjectId, data)
	if err != nil {
		log.Printf("[GCache SET ERROR] Failed to set project %s: %v", project.ProjectId, err)
		return err
	}

	log.Printf("[GCache SET] Cached project %s with TTL %v", project.ProjectId, 24*time.Hour)
	return nil
}

func (c *GCacheProjectCache) GetProjectByID(ctx context.Context, id string) (*projectpb.Project, error) {
	value, err := c.cache.Get(id)
	if err != nil {
		log.Printf("[GCache MISS] ProjectID: %s, error: %v", id, err)
		return nil, nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		log.Printf("[GCache TYPE MISMATCH] ProjectID: %s, stored value is not []byte", id)
		return nil, nil
	}

	var project projectpb.Project
	err = json.Unmarshal(bytes, &project)
	if err != nil {
		log.Printf("[GCache UNMARSHAL ERROR] ProjectID: %s, error: %v", id, err)
		return nil, err
	}

	log.Printf("[GCache HIT] ProjectID: %s, Name: %s, Description: %s\n", id, project.Name, project.Description)
	return &project, nil
}

func (c *GCacheProjectCache) DeleteProject(ctx context.Context, id string) error {
	_ = c.cache.Remove(id)
	log.Printf("[GCache DELETE] Removed project %s from cache", id)
	return nil
}
