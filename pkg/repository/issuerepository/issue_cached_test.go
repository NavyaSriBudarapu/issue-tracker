package issuerepository

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/issuemocks"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

func TestCreateIssue(t *testing.T) {
	ctx := context.Background()
	issue := &issuepb.Issue{
		IssueId:   "i1",
		ProjectId: "p1",
	}

	tests := []struct {
		name       string
		input      *issuepb.Issue
		setupMocks func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name:  "create success and cache success",
			input: issue,
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Create", mock.Anything, issue).Return(issue, nil)
				cache.On("SetIssue", mock.Anything, issue).Return(nil)
			},
			wantErr: false,
		},
		{
			name:  "create fails in db",
			input: issue,
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Create", mock.Anything, issue).Return((*issuepb.Issue)(nil), fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(issuemocks.MockIssueRepo)
			mockCache := new(issuemocks.MockIssueCache)
			tt.setupMocks(mockRepo, mockCache)

			repo := NewCachedIssueRepo(mockRepo, mockCache)
			got, err := repo.Create(ctx, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.input, got)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGetByID(t *testing.T) {
	ctx := context.Background()
	issue := &issuepb.Issue{
		IssueId:   "i1",
		ProjectId: "p1",
	}
	tests := []struct {
		name       string
		setupMocks func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "cache hit",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				cache.On("GetIssueByID", mock.Anything, "i1").Return(issue, nil)
			},
			wantErr: false,
		},
		{
			name: "cache miss then db hit and cache set",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				cache.On("GetIssueByID", mock.Anything, "i1").Return((*issuepb.Issue)(nil), fmt.Errorf("miss"))
				repo.On("GetByID", mock.Anything, "i1").Return(issue, nil)
				cache.On("SetIssue", mock.Anything, issue).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "cache miss and db fail",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				cache.On("GetIssueByID", mock.Anything, "i1").Return((*issuepb.Issue)(nil), fmt.Errorf("miss"))
				repo.On("GetByID", mock.Anything, "i1").Return((*issuepb.Issue)(nil), fmt.Errorf("db fail"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(issuemocks.MockIssueRepo)
			mockCache := new(issuemocks.MockIssueCache)
			tt.setupMocks(mockRepo, mockCache)

			repo := NewCachedIssueRepo(mockRepo, mockCache)
			got, err := repo.GetByID(ctx, "i1")

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "i1", got.IssueId)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestListIssues(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(issuemocks.MockIssueRepo)
	mockCache := new(issuemocks.MockIssueCache)

	issues := []*issuepb.Issue{
		{
			IssueId:   "i1",
			ProjectId: "p1",
		},
		{
			IssueId:   "i2",
			ProjectId: "p2",
		},
	}

	mockRepo.On("List", mock.Anything).Return(issues, nil)

	repo := NewCachedIssueRepo(mockRepo, mockCache)
	got, err := repo.List(ctx)

	assert.NoError(t, err)
	assert.Equal(t, issues, got)
	mockRepo.AssertExpectations(t)
}

func TestUpdateIssue(t *testing.T) {
	ctx := context.Background()
	issue := &issuepb.Issue{
		IssueId:   "i1",
		ProjectId: "p1",
	}
	tests := []struct {
		name       string
		setupMocks func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "update success and cache refresh",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Update", mock.Anything, issue).Return(issue, nil)
				cache.On("DeleteIssue", mock.Anything, issue.IssueId).Return(nil)
				cache.On("SetIssue", mock.Anything, issue).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "update db fails",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Update", mock.Anything, issue).Return((*issuepb.Issue)(nil), fmt.Errorf("fail"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(issuemocks.MockIssueRepo)
			mockCache := new(issuemocks.MockIssueCache)
			tt.setupMocks(mockRepo, mockCache)

			repo := NewCachedIssueRepo(mockRepo, mockCache)
			got, err := repo.Update(ctx, issue)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, issue.IssueId, got.IssueId)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestDeleteIssue(t *testing.T) {
	ctx := context.Background()
	issue := &issuepb.Issue{
		IssueId:   "i1",
		ProjectId: "p1",
	}
	tests := []struct {
		name       string
		setupMocks func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "delete success",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Delete", mock.Anything, issue.IssueId).Return(issue, nil)
				cache.On("DeleteIssue", mock.Anything, issue.IssueId).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "delete db fails",
			setupMocks: func(repo *issuemocks.MockIssueRepo, cache *issuemocks.MockIssueCache) {
				repo.On("Delete", mock.Anything, issue.IssueId).Return((*issuepb.Issue)(nil), fmt.Errorf("fail"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(issuemocks.MockIssueRepo)
			mockCache := new(issuemocks.MockIssueCache)
			tt.setupMocks(mockRepo, mockCache)

			repo := NewCachedIssueRepo(mockRepo, mockCache)
			got, err := repo.Delete(ctx, issue.IssueId)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, issue.IssueId, got.IssueId)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}
