package projectmocks

import (
	"context"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/mock"
)

type MockProjectCache struct {
	mock.Mock
}

func (m *MockProjectCache) GetProjectByID(ctx context.Context, id string) (*projectpb.Project, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*projectpb.Project), args.Error(1)
}

func (m *MockProjectCache) SetProject(ctx context.Context, Project *projectpb.Project) error {
	args := m.Called(ctx, Project)
	return args.Error(0)
}

func (m *MockProjectCache) DeleteProject(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

