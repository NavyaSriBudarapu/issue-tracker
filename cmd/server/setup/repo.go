package setup

import (
	"log"
	"time"

	"git.epam.com/go-language-global-mentoring-program/pkg/cache"
	"git.epam.com/go-language-global-mentoring-program/pkg/cache/issuecache"
	"git.epam.com/go-language-global-mentoring-program/pkg/cache/projectcache"
	"git.epam.com/go-language-global-mentoring-program/pkg/cache/usercache"
	"git.epam.com/go-language-global-mentoring-program/pkg/config"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/dbinterface"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/projectrepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/repositoryuser"
	"gorm.io/gorm"
)

func SetupRepositories(cfg *config.Config, db *gorm.DB) (
	repositoryuser.UserRepository,
	projectrepository.ProjectRepository,
	issuerepository.IssueRepository,
) {
	switch cfg.StorageBackend {
	case "postgresdb":
		dbWrapper := &dbinterface.GormDBWrapper{Db: db}

		pgUserRepo := repositoryuser.NewPgUserRepo(dbWrapper)
		pgProjectRepo := projectrepository.NewPgProjectRepo(dbWrapper)
		pgIssueRepo := issuerepository.NewPgIssueRepo(dbWrapper)

		var userCache usercache.UserCacheInterface
		var projectCache projectcache.ProjectCacheInterface
		var issueCache issuecache.IssueCacheInterface

		switch cfg.CacheBackend {
		case "redis":
			err := cache.InitRedisClient()
			if err != nil {
				log.Fatalf("failed to initialise redis client: %v", err)
			}
			userCache = usercache.NewUserRedisCache(cache.RedisClient)
			projectCache = projectcache.NewProjectRedisCache(cache.RedisClient)
			issueCache = issuecache.NewIssueRedisCache(cache.RedisClient)

		case "gcache":
			userCache = usercache.NewGCacheUserCache(1000, 24*time.Hour)
			projectCache = projectcache.NewGCacheProjectCache(1000, 24*time.Hour)
			issueCache = issuecache.NewGCacheIssueCache(1000, 24*time.Hour)

		default:
			log.Fatalf("unknown cache backend: %s", cfg.CacheBackend)
		}

		// Wrap the DB repositories with cache wrappers
		cachedUserRepo := repositoryuser.NewCachedUserRepo(pgUserRepo, userCache, pgIssueRepo, issueCache)

		// cachedUserRepo := repositoryuser.NewCachedUserRepo(pgUserRepo, userCache)
		cachedProjectRepo := projectrepository.NewCachedProjectRepo(pgProjectRepo, projectCache, issueCache)
		cachedIssueRepo := issuerepository.NewCachedIssueRepo(pgIssueRepo, issueCache)

		return cachedUserRepo, cachedProjectRepo, cachedIssueRepo

	case "inmemory":
		return repositoryuser.NewMemDbUserRepo(),
			projectrepository.NewMemDbProjectRepo(),
			issuerepository.NewMemDbIssueRepo()

	default:
		log.Fatal("unknown storage backend: " + cfg.StorageBackend)
		return nil, nil, nil
	}
}
