package projectsvc

import (
	"context"
	"errors"
	"os"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/projectmocks"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMain(m *testing.M) {
	if err := loggers.Init(); err != nil {
		panic("failed to init logger: " + err.Error())
	}
	os.Exit(m.Run())
}

// === CREATE PROJECT TESTS ===
func TestCreateProject(t *testing.T) {
	tests := []struct {
		name            string
		req             *projectpb.CreateProjectRequest
		setupMocks      func(repo *projectmocks.MockProjectRepo)
		expectedProject *projectpb.Project
		expectedError   bool
		errorContains   string
	}{
		{
			name: "create project success",
			req: &projectpb.CreateProjectRequest{
				Name:        "project 1",
				Description: "description of project",
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Create", mock.Anything, mock.Anything).Return(&projectpb.Project{
					Name:        "project 1",
					Description: "description of project",
				}, nil)
			},
			expectedProject: &projectpb.Project{
				Name:        "project 1",
				Description: "description of project",
			},
			expectedError: false,
		},
		{
			name: "create project failed",
			req: &projectpb.CreateProjectRequest{
				Name:        "project 1",
				Description: "description of project",
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Create", mock.Anything, mock.Anything).Return((*projectpb.Project)(nil), errors.New("failed to create a project"))
			},
			expectedError: true,
			errorContains: "failed to create a project",
		},
		{
			name:          "validation failure",
			req:           &projectpb.CreateProjectRequest{},
			setupMocks:    func(repo *projectmocks.MockProjectRepo) {},
			expectedError: true,
			errorContains: "validation failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(projectmocks.MockProjectRepo)
			server := &ProjectServer{
				ProjectRepo: mockRepo,
			}

			tc.setupMocks(mockRepo)
			resp, err := server.CreateProject(context.Background(), tc.req)

			if tc.expectedError {
				assert.Nil(t, resp)
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}

			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedProject, resp.Project)
			}
			mockRepo.AssertExpectations(t)
		})

	}
}

// === GET PROJECT TESTS ===
func TestGetProject(t *testing.T) {
	testpid := uuid.NewString()
	tests := []struct {
		name            string
		pid             string
		project         *projectpb.GetProjectRequest
		setupMocks      func(repo *projectmocks.MockProjectRepo)
		expectedProject *projectpb.Project
		expectedError   bool
		errorContains   string
	}{
		{
			name: "get project success",
			pid:  testpid,
			project: &projectpb.GetProjectRequest{
				ProjectId: testpid,
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("GetByID", mock.Anything, testpid).Return(&projectpb.Project{
					Name:        "project 1",
					Description: "description",
					ProjectId:   testpid,
				}, nil)
			},
			expectedProject: &projectpb.Project{
				Name:        "project 1",
				Description: "description",
				ProjectId:   testpid,
			},
			expectedError: false,
		},
		{
			name: "get project failed",
			pid:  testpid,
			project: &projectpb.GetProjectRequest{
				ProjectId: testpid,
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("GetByID", mock.Anything, testpid).Return(nil, errors.New("failed to get project"))
			},
			expectedError: true,
			errorContains: "failed to get project",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(projectmocks.MockProjectRepo)
			server := &ProjectServer{
				ProjectRepo: mockRepo,
			}
			tc.setupMocks(mockRepo)
			resp, err := server.GetProject(context.Background(), tc.project)
			if tc.expectedError {
				assert.Nil(t, resp)
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}

			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tc.expectedProject, resp.Project)
			}
			mockRepo.AssertExpectations(t)
		})

	}
}

// === LIST PROJECTS TESTS ===
func TestListProjects(t *testing.T) {
	tests := []struct {
		name             string
		setupMocks       func(repo *projectmocks.MockProjectRepo)
		expectedProjects []*projectpb.Project
		expectedError    bool
		errorContains    string
	}{
		{
			name: "list project success",
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("List", mock.Anything).Return([]*projectpb.Project{
					{ProjectId: "123", Name: "proj1", Description: "description"},
					{ProjectId: "234", Name: "proj2", Description: "description"},
				}, nil)
			},
			expectedProjects: []*projectpb.Project{
				{ProjectId: "123", Name: "proj1", Description: "description"},
				{ProjectId: "234", Name: "proj2", Description: "description"},
			},
			expectedError: false,
		},
		{
			name: "list projects failed",
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("List", mock.Anything).Return(([]*projectpb.Project)(nil), errors.New("could not list projects"))
			},
			expectedError: true,
			errorContains: "could not list projects",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(projectmocks.MockProjectRepo)
			server := &ProjectServer{
				ProjectRepo: mockRepo,
			}

			tc.setupMocks(mockRepo)

			resp, err := server.ListProjects(context.Background(), &projectpb.ListProjectsRequest{})

			if tc.expectedError {
				assert.Nil(t, resp)
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedProjects, resp.Projects)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

// === UPDATE PROJECT TESTS ===
func TestUpdateProject(t *testing.T) {
	testpid := uuid.NewString()
	tests := []struct {
		name          string
		request       *projectpb.UpdateProjectRequest
		setupMocks    func(repo *projectmocks.MockProjectRepo)
		expected      *projectpb.Project
		expectedError bool
		errorContains string
	}{
		{
			name: "update project success",
			request: &projectpb.UpdateProjectRequest{
				Project: &projectpb.Project{
					ProjectId:   testpid,
					Name:        "proj 1",
					Description: "description",
				},
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Update", mock.Anything, mock.Anything).Return(&projectpb.Project{
					ProjectId:   testpid,
					Name:        "proj 1",
					Description: "description",
				}, nil)
			},
			expected: &projectpb.Project{
				ProjectId:   testpid,
				Name:        "proj 1",
				Description: "description",
			},
			expectedError: false,
		},
		{
			name: "update project failed",
			request: &projectpb.UpdateProjectRequest{
				Project: &projectpb.Project{
					ProjectId:   testpid,
					Name:        "proj 1",
					Description: "description",
				},
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Update", mock.Anything, mock.Anything).Return((*projectpb.Project)(nil), errors.New("failed to update project"))
			},
			expectedError: true,
			errorContains: "failed to update project",
		},
		{
			name: "validation failed",
			request: &projectpb.UpdateProjectRequest{
				Project: &projectpb.Project{
					ProjectId:   testpid,
					Name:        "",
					Description: "description",
				},
			},
			setupMocks:    func(repo *projectmocks.MockProjectRepo) {},
			expectedError: true,
			errorContains: "validation failed",
		},
		{
			name:          "nil failure",
			request:       nil,
			setupMocks:    func(repo *projectmocks.MockProjectRepo) {},
			expectedError: true,
			errorContains: "project ID and name are required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(projectmocks.MockProjectRepo)
			server := &ProjectServer{
				ProjectRepo: mockRepo,
			}

			tc.setupMocks(mockRepo)
			resp, err := server.UpdateProject(context.Background(), tc.request)
			if tc.expectedError {
				assert.Nil(t, resp)
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, resp)
			}
			mockRepo.AssertExpectations(t)
		})

	}
}

// === DELETE PROJECT TESTS ===
func TestDeleteProject(t *testing.T) {
	testpid := uuid.NewString()
	testProject := &projectpb.Project{
		ProjectId:   testpid,
		Name:        "proj 1",
		Description: "description",
	}
	tests := []struct {
		name            string
		pid             string
		request         *projectpb.DeleteProjectRequest
		setupMocks      func(repo *projectmocks.MockProjectRepo)
		expectedProject *projectpb.Project
		expectedError   bool
		errorContains   string
	}{
		{
			name: "delete project success",
			pid:  testpid,
			request: &projectpb.DeleteProjectRequest{
				ProjectId: testpid,
			},
			expectedProject: testProject,
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Delete", mock.Anything, testpid).Return(testProject, nil)
			},
			expectedError: false,
		},
		{
			name: "delete project failure",
			pid:  testpid,
			request: &projectpb.DeleteProjectRequest{
				ProjectId: testpid,
			},
			setupMocks: func(repo *projectmocks.MockProjectRepo) {
				repo.On("Delete", mock.Anything, testpid).Return((*projectpb.Project)(nil), errors.New("failed to delete project"))
			},
			expectedError: true,
			errorContains: "failed to delete project",
		},
		{
			name:          "validation failure",
			request:       &projectpb.DeleteProjectRequest{},
			pid:           "",
			setupMocks:    func(repo *projectmocks.MockProjectRepo) {},
			expectedError: true,
			errorContains: "validation failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(projectmocks.MockProjectRepo)
			server := &ProjectServer{
				ProjectRepo: mockRepo,
			}
			tc.setupMocks(mockRepo)
			resp, err := server.DeleteProject(context.Background(), tc.request)
			if tc.expectedError {
				assert.Nil(t, resp)
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedProject.Name, resp.Name)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}
