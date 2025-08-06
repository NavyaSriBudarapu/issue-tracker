package issuerepository

import (
	"context"
	"log"

	"git.epam.com/go-language-global-mentoring-program/pkg/cache/issuecache"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

type CachedIssueRepo struct {
	dbRepo      IssueRepository
	issueCached issuecache.IssueCacheInterface
}

func NewCachedIssueRepo(dbRepo IssueRepository, cache issuecache.IssueCacheInterface) IssueRepository {
	return &CachedIssueRepo{
		dbRepo:      dbRepo,
		issueCached: cache,
	}
}


func (c *CachedIssueRepo) Create(ctx context.Context, iss *issuepb.Issue) (*issuepb.Issue, error) {
	issue, err := c.dbRepo.Create(ctx, iss)
	if err != nil {
		return nil, err
	}
	_ = c.issueCached.SetIssue(ctx, issue)
	return issue, err
}

func (c *CachedIssueRepo) GetByID(ctx context.Context, id string) (*issuepb.Issue, error) {
	//first check the redis
	cachedIssue, err := c.issueCached.GetIssueByID(ctx, id)
	if err == nil && cachedIssue != nil {
		return cachedIssue, err
	}

	//then fall back to db
	issue, err := c.dbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	//set the data in the redis
	_ = c.issueCached.SetIssue(ctx, issue)
	return issue, nil
}

func (c *CachedIssueRepo) List(ctx context.Context) ([]*issuepb.Issue, error) {
	log.Printf("[DB] Listing all issues (not cached)")
	return c.dbRepo.List(ctx)
}

func (c *CachedIssueRepo) Update(ctx context.Context, iss *issuepb.Issue) (*issuepb.Issue, error) {
	issue, err := c.dbRepo.Update(ctx, iss)
	if err != nil {
		return nil, err
	}
	_ = c.issueCached.DeleteIssue(ctx, issue.IssueId)
	_ = c.issueCached.SetIssue(ctx, issue)
	return issue, nil
}

func (c *CachedIssueRepo) Delete(ctx context.Context, id string) (*issuepb.Issue, error) {
	issue, err := c.dbRepo.Delete(ctx, id)
	if err != nil {
		return nil, err
	}

	_ = c.issueCached.DeleteIssue(ctx, id)
	return issue, nil
}

// Implement GetIssueIDsByAssigneeID by delegating to dbRepo
func (c *CachedIssueRepo) GetIssueIDsByAssigneeID(ctx context.Context, assigneeID string) ([]string, error) {
	return c.dbRepo.GetIssueIDsByAssigneeID(ctx, assigneeID)
}