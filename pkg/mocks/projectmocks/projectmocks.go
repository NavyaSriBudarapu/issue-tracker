package projectmocks

import (
	"context"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/mock"
)

type MockProjectRepo struct {
	mock.Mock
}

func (m *MockProjectRepo) Create(ctx context.Context, u *projectpb.Project) (*projectpb.Project, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(*projectpb.Project), args.Error(1)
}

func (m *MockProjectRepo) GetByID(ctx context.Context, id string) (*projectpb.Project, error) {
	args := m.Called(ctx, id)
	if proj, ok := args.Get(0).(*projectpb.Project); ok {
		return proj, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockProjectRepo) List(ctx context.Context) ([]*projectpb.Project, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*projectpb.Project), args.Error(1)
}

func (m *MockProjectRepo) Update(ctx context.Context, u *projectpb.Project) (*projectpb.Project, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(*projectpb.Project), args.Error(1)
}

func (m *MockProjectRepo) Delete(ctx context.Context, id string) (*projectpb.Project, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*projectpb.Project), args.Error(1)
}

func (m *MockProjectRepo) GetIssueIDsByProjectID(ctx context.Context, projectID string) ([]string, error) {
	args := m.Called(ctx, projectID)
	if ids, ok := args.Get(0).([]string); ok {
		return ids, args.Error(1)
	}
	return nil, args.Error(1)
}