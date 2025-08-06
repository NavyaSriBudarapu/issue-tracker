package projectrepository

import (
	"context"
	"log"

	"git.epam.com/go-language-global-mentoring-program/pkg/cache/issuecache" // Include issue cache
	"git.epam.com/go-language-global-mentoring-program/pkg/cache/projectcache"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
)

type CachedProjectRepo struct {
	dbRepo       ProjectRepository
	projectCache projectcache.ProjectCacheInterface
	issueCache   issuecache.IssueCacheInterface // Add issue cache interface
}

func NewCachedProjectRepo(dbRepo ProjectRepository, projectCache projectcache.ProjectCacheInterface, issueCache issuecache.IssueCacheInterface) ProjectRepository {
	return &CachedProjectRepo{
		dbRepo:       dbRepo,
		projectCache: projectCache,
		issueCache:   issueCache,
	}
}

// Create a new project in the database and cache
func (c *CachedProjectRepo) Create(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	project, err := c.dbRepo.Create(ctx, p)
	if err != nil {
		return nil, err
	}
	_ = c.projectCache.SetProject(ctx, project)
	return project, nil
}

// Get project by ID. First check cache, then DB, and cache result if it's a DB hit.
func (c *CachedProjectRepo) GetByID(ctx context.Context, id string) (*projectpb.Project, error) {
	// First check the cache
	cachedProject, err := c.projectCache.GetProjectByID(ctx, id)
	if err == nil && cachedProject != nil {
		return cachedProject, nil
	}

	// Fallback to DB
	project, err := c.dbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache the result
	_ = c.projectCache.SetProject(ctx, project)
	return project, nil
}

// List all projects (not cached)
func (c *CachedProjectRepo) List(ctx context.Context) ([]*projectpb.Project, error) {
	log.Printf("[DB] Listing all projects (not cached)")
	return c.dbRepo.List(ctx)
}

// Update project in DB and cache. Invalidate and refresh cache.
func (c *CachedProjectRepo) Update(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	project, err := c.dbRepo.Update(ctx, p)
	if err != nil {
		return nil, err
	}

	// Invalidate cache for the project
	_ = c.projectCache.DeleteProject(ctx, project.ProjectId)

	// Cache updated project
	_ = c.projectCache.SetProject(ctx, project)
	return project, nil
}

// Delete project in DB and cache. Also invalidate all related issues' cache.
func (c *CachedProjectRepo) Delete(ctx context.Context, id string) (*projectpb.Project, error) {
	// Fetch related Issue IDs before deleting the project
	issueIDs, err := c.dbRepo.GetIssueIDsByProjectID(ctx, id)
	if err != nil {
		log.Printf("Failed to fetch issue IDs for project %s: %v", id, err)
	}

	// Delete the project from DB
	project, err := c.dbRepo.Delete(ctx, id)
	if err != nil {
		return nil, err
	}

	// Invalidate project cache
	_ = c.projectCache.DeleteProject(ctx, id)

	// Invalidate cache for all associated issues
	for _, issueID := range issueIDs {
		_ = c.issueCache.DeleteIssue(ctx, issueID)
	}

	return project, nil
}

// Delegate GetIssueIDsByProjectID to the underlying dbRepo
func (c *CachedProjectRepo) GetIssueIDsByProjectID(ctx context.Context, projectID string) ([]string, error) {
	return c.dbRepo.GetIssueIDsByProjectID(ctx, projectID)
}
