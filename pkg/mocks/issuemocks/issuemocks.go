package issuemocks

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/stretchr/testify/mock"
)

type MockIssueRepo struct {
	mock.Mock
}

func (m *MockIssueRepo) Create(ctx context.Context, iss *issue.Issue) (*issue.Issue, error) {
	args := m.Called(ctx, iss)
	return args.Get(0).(*issue.Issue), args.Error(1)
}

func (m *MockIssueRepo) GetByID(ctx context.Context, id string) (*issue.Issue, error) {
	args := m.Called(ctx, id)
	if iss, ok := args.Get(0).(*issue.Issue); ok {
		return iss, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockIssueRepo) List(ctx context.Context) ([]*issue.Issue, error) {
	args := m.Called(ctx)
	if issues, ok := args.Get(0).([]*issue.Issue); ok {
		return issues, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockIssueRepo) Update(ctx context.Context, iss *issue.Issue) (*issue.Issue, error) {
	args := m.Called(ctx, iss)
	return args.Get(0).(*issue.Issue), args.Error(1)
}

func (m *MockIssueRepo) Delete(ctx context.Context, id string) (*issue.Issue, error) {
	args := m.Called(ctx, id)
	if iss, ok := args.Get(0).(*issue.Issue); ok {
		return iss, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockIssueRepo) GetIssueIDsByAssigneeID(ctx context.Context, assigneeID string) ([]string, error) {
	args := m.Called(ctx, assigneeID)
	return args.Get(0).([]string), args.Error(1)
}
