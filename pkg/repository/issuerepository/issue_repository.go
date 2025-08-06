package issuerepository

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

type IssueRepository interface {
	Create(ctx context.Context, iss *issue.Issue) (*issue.Issue, error)
	GetByID(ctx context.Context, id string) (*issue.Issue, error)
	List(ctx context.Context) ([]*issue.Issue, error)
	Update(ctx context.Context, iss *issue.Issue) (*issue.Issue, error)
	Delete(ctx context.Context, id string) (*issue.Issue, error)
	GetIssueIDsByAssigneeID(ctx context.Context, assigneeID string) ([]string, error) // Fetch related issue IDs

}
