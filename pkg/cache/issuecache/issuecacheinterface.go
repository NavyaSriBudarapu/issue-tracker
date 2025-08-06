package issuecache

import (
	"context"

	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

type IssueCacheInterface interface {
	GetIssueByID(ctx context.Context, id string) (*issuepb.Issue, error)
	SetIssue(ctx context.Context, iss *issuepb.Issue) error
	DeleteIssue(ctx context.Context, id string) error
}
