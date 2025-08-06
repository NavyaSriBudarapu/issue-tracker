package projectrepository

import (
	"context"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
)

type ProjectRepository interface {
	Create(ctx context.Context, project *projectpb.Project) (*projectpb.Project, error)
	GetByID(ctx context.Context, id string) (*projectpb.Project, error)
	List(ctx context.Context) ([]*projectpb.Project, error)
	Update(ctx context.Context, project *projectpb.Project) (*projectpb.Project, error)
	Delete(ctx context.Context, id string) (*projectpb.Project, error)
	GetIssueIDsByProjectID(ctx context.Context, projectID string) ([]string, error) // New method
}
