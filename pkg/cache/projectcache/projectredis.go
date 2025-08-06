package projectcache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/redis/go-redis/v9"
)

type ProjectRedisCache struct {
	client *redis.Client
}

func NewProjectRedisCache(redisClient *redis.Client) *ProjectRedisCache {
	if redisClient == nil {
		panic("redisClient is nil in NewProjectRedisCache")
	}
	return &ProjectRedisCache{
		client: redisClient,
	}
}

const (
	projectCacheKeyPrefix = "project:"
	defaultTTL            = 24 * time.Hour // TTL for cache entries
)

func (c *ProjectRedisCache) SetProject(ctx context.Context, project *projectpb.Project) error {
	key := projectCacheKeyPrefix + project.ProjectId

	data, err := json.Marshal(project)
	if err != nil {
		log.Printf("[REDIS ERROR] failed to marshal project %s: %v", project.ProjectId, err)
		return fmt.Errorf("Failed to marshal project: %w", err)
	}

	err = c.client.Set(ctx, key, data, defaultTTL).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] failed to set project %s in cache: %v", project.ProjectId, err)
		return fmt.Errorf("failed to cache projec: %w", err)
	}
	log.Printf("[REDIS SET] Cached project %s with TTL %v", project.ProjectId, defaultTTL)
	return nil
}

func (c *ProjectRedisCache) GetProjectByID(ctx context.Context, id string) (*projectpb.Project, error) {
	key := projectCacheKeyPrefix + id
	data, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			log.Printf("[REDIS MISS] projectID: %s", id)
			return nil, nil
		}
		log.Printf("[REDIS ERROR] failed to get project %s from cache: %v", id, err)
		return nil, fmt.Errorf("failed to get project from cache: %w", err)
	}

	var project projectpb.Project
	err = json.Unmarshal([]byte(data), &project)
	if err != nil {
		log.Printf("[REDIS ERROR] failed to unmarshal cached project %s: %v", id, err)
		return nil, fmt.Errorf("failed to unmarshal cached project: %w", err)
	}

	log.Printf("[REDIS HIT] ProjectID: %s, Name: %s, Description: %s", id, project.Name, project.Description)
	return &project, nil
}

func (c *ProjectRedisCache) DeleteProject(ctx context.Context, id string) error {
	key := projectCacheKeyPrefix + id
	err := c.client.Del(ctx, key).Err()
	if err != nil {
		log.Printf("[REDIS ERROR] failed to delete project %s from cache: %v", id, err)
		return fmt.Errorf("failed to delete project from cache: %w", err)
	}
	log.Printf("[REDIS DELETE] Deleted project %s from cache", id)
	return nil
}
