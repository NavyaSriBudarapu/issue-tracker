package repositoryuser

import (
	"context"
	"fmt"
	"log"

	"git.epam.com/go-language-global-mentoring-program/pkg/cache/issuecache"
	"git.epam.com/go-language-global-mentoring-program/pkg/cache/usercache"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
)

type CachedUserRepo struct {
	dbRepo     UserRepository
	userCache  usercache.UserCacheInterface
	issueRepo  issuerepository.IssueRepository // Add reference to the issue repository
	issueCache issuecache.IssueCacheInterface  // Add reference to the issue cache interface
}

func NewCachedUserRepo(
	dbRepo UserRepository,
	userCache usercache.UserCacheInterface,
	issueRepo issuerepository.IssueRepository, // Accept issue repository
	issueCache issuecache.IssueCacheInterface, // Accept issue cache
) UserRepository {
	return &CachedUserRepo{
		dbRepo:     dbRepo,
		userCache:  userCache,
		issueRepo:  issueRepo,  // Initialize issue repository
		issueCache: issueCache, // Initialize issue cache
	}
}

// type CachedUserRepo struct {
// 	dbRepo    UserRepository
// 	userCache usercache.UserCacheInterface
// }

// func NewCachedUserRepo(dbRepo UserRepository, cache usercache.UserCacheInterface) UserRepository {
// 	return &CachedUserRepo{
// 		dbRepo:    dbRepo,
// 		userCache: cache,
// 	}
// }

func (c *CachedUserRepo) Create(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	user, err := c.dbRepo.Create(ctx, u)
	if err != nil {
		return nil, err
	}
	_ = c.userCache.SetUser(ctx, user)
	return user, nil
}

func (c *CachedUserRepo) GetByID(ctx context.Context, id string) (*userpb.User, error) {
	// checks the cache
	cachedUser, err := c.userCache.GetUserByID(ctx, id)
	if err == nil && cachedUser != nil {
		return cachedUser, nil
	}

	//then falls back to the db
	user, err := c.dbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	//then sets the data into the cache
	_ = c.userCache.SetUser(ctx, user)
	return user, nil
}

func (c *CachedUserRepo) GetByEmail(ctx context.Context, email string) (*userpb.User, error) {
	user, err := c.dbRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	log.Printf("[DB] Fetched user by email: %s", email)
	return user, nil
}

func (c *CachedUserRepo) List(ctx context.Context) ([]*userpb.User, error) {
	log.Printf("[DB] Listing all users (not cached)")
	return c.dbRepo.List(ctx)
}

func (c *CachedUserRepo) Update(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	user, err := c.dbRepo.Update(ctx, u)
	if err != nil {
		return nil, err
	}
	// deleting user from cache after updating
	_ = c.userCache.DeleteUser(ctx, user.UserId)
	// creating the new user in the cache after update
	_ = c.userCache.SetUser(ctx, user)
	return user, nil
}

func (c *CachedUserRepo) Delete(ctx context.Context, id string) (*userpb.User, error) {
	// Step 1: Fetch the user from the database to ensure it exists
	user, err := c.dbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	// Step 2: Check for any issues assigned to the user
	relatedIssues, err := c.issueRepo.GetIssueIDsByAssigneeID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check related issues: %w", err)
	}

	// If the user is related to any issues, prevent deletion
	if len(relatedIssues) > 0 {
		return nil, fmt.Errorf("user %s is assigned to issues and cannot be deleted", id)
	}

	// Step 3: Delete the user from the database
	user, err = c.dbRepo.Delete(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete user: %w", err)
	}

	// Step 4: Invalidate user cache
	if cacheErr := c.userCache.DeleteUser(ctx, id); cacheErr != nil {
		log.Printf("[CACHE] Failed to delete user cache for %s: %v", id, cacheErr)
		// Not critical to stop; user deletion was successful, but cache deletion failed.
	}

	return user, nil
}

