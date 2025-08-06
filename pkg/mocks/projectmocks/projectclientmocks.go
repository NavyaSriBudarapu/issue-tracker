package projectmocks

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
)

type MockProjectServiceClient struct {
	mock.Mock
}

func (m *MockProjectServiceClient) CreateProject(ctx context.Context, in *project.CreateProjectRequest, opts ...grpc.CallOption) (*project.CreateProjectResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*project.CreateProjectResponse)
	return resp, args.Error(1)
}

func (m *MockProjectServiceClient) GetProject(ctx context.Context, in *project.GetProjectRequest, opts ...grpc.CallOption) (*project.GetProjectResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*project.GetProjectResponse)
	return resp, args.Error(1)
}

func (m *MockProjectServiceClient) ListProjects(ctx context.Context, in *project.ListProjectsRequest, opts ...grpc.CallOption) (*project.ListProjectsResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*project.ListProjectsResponse)
	return resp, args.Error(1)
}

func (m *MockProjectServiceClient) UpdateProject(ctx context.Context, in *project.UpdateProjectRequest, opts ...grpc.CallOption) (*project.Project, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*project.Project)
	return resp, args.Error(1)
}

func (m *MockProjectServiceClient) DeleteProject(ctx context.Context, in *project.DeleteProjectRequest, opts ...grpc.CallOption) (*project.Project, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*project.Project)
	return resp, args.Error(1)
}
