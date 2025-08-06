package projectcache

import (
	"context"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
)

type ProjectCacheInterface interface {
	GetProjectByID(ctx context.Context, id string) (*projectpb.Project, error)
	SetProject(ctx context.Context, project *projectpb.Project) error
	DeleteProject(ctx context.Context, id string) error
}
