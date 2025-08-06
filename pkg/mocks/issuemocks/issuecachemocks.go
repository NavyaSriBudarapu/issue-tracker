package issuemocks

import (
	"context"

	Issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/stretchr/testify/mock"
)

type MockIssueCache struct {
	mock.Mock
}

func (m *MockIssueCache) GetIssueByID(ctx context.Context, id string) (*Issuepb.Issue, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*Issuepb.Issue), args.Error(1)
}

func (m *MockIssueCache) SetIssue(ctx context.Context, Issue *Issuepb.Issue) error {
	args := m.Called(ctx, Issue)
	return args.Error(0)
}

func (m *MockIssueCache) DeleteIssue(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

