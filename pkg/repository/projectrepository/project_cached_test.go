package projectrepository

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/issuemocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/projectmocks"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
)

func TestCreateProject(t *testing.T) {
	ctx := context.Background()
	project := &projectpb.Project{
		ProjectId: "p1",
		Name:      "Test Project",
	}

	tests := []struct {
		name       string
		input      *projectpb.Project
		setupMocks func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name:  "create success and cache success",
			input: project,
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				repo.On("Create", mock.Anything, project).Return(project, nil)
				cache.On("SetProject", mock.Anything, project).Return(nil)
			},
			wantErr: false,
		},
		{
			name:  "create fails in db",
			input: project,
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				repo.On("Create", mock.Anything, project).Return((*projectpb.Project)(nil), fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize mocks
			mockRepo := new(projectmocks.MockProjectRepo)
			mockCache := new(projectmocks.MockProjectCache)
			mockIssueCache := new(issuemocks.MockIssueCache)

			// Setup mocks
			tt.setupMocks(mockRepo, mockCache, mockIssueCache)

			// Create CachedProjectRepo with the required dependencies
			repo := NewCachedProjectRepo(mockRepo, mockCache, mockIssueCache)

			// Execute the test
			got, err := repo.Create(ctx, tt.input)

			// Assert results
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.input, got)
			}

			// Verify the expectations
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockIssueCache.AssertExpectations(t)
		})
	}
}

func TestListProjects(t *testing.T) {
	ctx := context.Background()

	// Initialize mocks
	mockRepo := new(projectmocks.MockProjectRepo)
	mockCache := new(projectmocks.MockProjectCache)
	mockIssueCache := new(issuemocks.MockIssueCache) // Add mock for IssueCache

	projects := []*projectpb.Project{
		{ProjectId: "p1", Name: "Project 1"},
		{ProjectId: "p2", Name: "Project 2"},
	}

	// Mock the List call on the repo
	mockRepo.On("List", mock.Anything).Return(projects, nil)

	// Create CachedProjectRepo with required dependencies
	repo := NewCachedProjectRepo(mockRepo, mockCache, mockIssueCache) // Add mockIssueCache

	// Call the List method and validate
	got, err := repo.List(ctx)

	assert.NoError(t, err)
	assert.Equal(t, projects, got)

	mockRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUpdateProject(t *testing.T) {
	ctx := context.Background()
	project := &projectpb.Project{
		ProjectId: "p1",
		Name:      "Updated Project",
	}

	tests := []struct {
		name       string
		setupMocks func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "update and cache refresh",
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				repo.On("Update", mock.Anything, project).Return(project, nil)
				cache.On("DeleteProject", mock.Anything, project.ProjectId).Return(nil)
				cache.On("SetProject", mock.Anything, project).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "update fails",
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				repo.On("Update", mock.Anything, project).Return((*projectpb.Project)(nil), fmt.Errorf("db update failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize mocks
			mockRepo := new(projectmocks.MockProjectRepo)
			mockCache := new(projectmocks.MockProjectCache)
			mockIssueCache := new(issuemocks.MockIssueCache) // Add mock for IssueCache

			tt.setupMocks(mockRepo, mockCache, mockIssueCache)

			// Create CachedProjectRepo with required dependencies
			repo := NewCachedProjectRepo(mockRepo, mockCache, mockIssueCache) // Add mockIssueCache

			got, err := repo.Update(ctx, project)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, project.ProjectId, got.ProjectId)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestDeleteProject(t *testing.T) {
	ctx := context.Background()
	project := &projectpb.Project{
		ProjectId: "p1",
		Name:      "Project X",
	}

	tests := []struct {
		name       string
		setupMocks func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "delete success",
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				// Mock the ProjectRepo Delete function
				repo.On("Delete", mock.Anything, project.ProjectId).Return(project, nil)

				// Mock GetIssueIDsByProjectID response (assume project p1 has 2 issues)
				repo.On("GetIssueIDsByProjectID", mock.Anything, project.ProjectId).Return([]string{"issue1", "issue2"}, nil)

				// Mock the ProjectCache DeleteProject function
				cache.On("DeleteProject", mock.Anything, project.ProjectId).Return(nil)

				// Mock IssueCache DeleteIssue calls for each issue
				issueCache.On("DeleteIssue", mock.Anything, "issue1").Return(nil)
				issueCache.On("DeleteIssue", mock.Anything, "issue2").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "delete fails",
			setupMocks: func(repo *projectmocks.MockProjectRepo, cache *projectmocks.MockProjectCache, issueCache *issuemocks.MockIssueCache) {
				// Mock the ProjectRepo Delete failure
				repo.On("Delete", mock.Anything, project.ProjectId).Return((*projectpb.Project)(nil), fmt.Errorf("db delete failed"))

				// Mock GetIssueIDsByProjectID (won't be called in this case, but add a fallback)
				repo.On("GetIssueIDsByProjectID", mock.Anything, project.ProjectId).Return([]string{}, nil)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize mocks
			mockRepo := new(projectmocks.MockProjectRepo)
			mockCache := new(projectmocks.MockProjectCache)
			mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock

			// Setup mocks
			tt.setupMocks(mockRepo, mockCache, mockIssueCache)

			// Pass IssueCache to CachedProjectRepo
			repo := NewCachedProjectRepo(mockRepo, mockCache, mockIssueCache)

			// Call Delete and verify results
			got, err := repo.Delete(ctx, project.ProjectId)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, project.ProjectId, got.ProjectId)
			}

			// Verify all mock expectations were met
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockIssueCache.AssertExpectations(t)
		})
	}
}
