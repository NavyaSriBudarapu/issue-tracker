package issuecache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/gcachemocks"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"

	"github.com/stretchr/testify/assert"
)

func TestGcache_SetIssue(t *testing.T) {
	ctx := context.Background()
	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name       string
		issue      *issuepb.Issue
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:  "set issue success",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(issueObj)
				mock.On("Set", issueObj.IssueId, jsonData).Return(nil)
			},
			wantErr: false,
		},
		{
			name:  "set issue failed",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(issueObj)
				mock.On("Set", issueObj.IssueId, jsonData).Return(fmt.Errorf("failed to set issue"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			cache := &GCacheIssueCache{
				cache: mockCache,
			}
			tt.setupmocks(mockCache)
			err := cache.SetIssue(ctx, tt.issue)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGcache_GetIssueByID(t *testing.T) {
	ctx := context.Background()
	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name       string
		issue      *issuepb.Issue
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:  "get issue success",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(issueObj)
				mock.On("Get", issueObj.IssueId).Return(jsonData, nil)
			},
			wantErr: false,
		},
		{
			name:  "get issue failed",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				// jsonData, _ := json.Marshal(issueObj)
				mock.On("Get", issueObj.IssueId).Return(nil, fmt.Errorf("failed to set issue"))
			},
			wantErr: false,
		},
		{
			name:  "unmarshal failed",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", issueObj.IssueId).Return([]byte("invalid data"), nil)
			},
			wantErr: true,
		},
		{
			name:  "type mismatch",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", issueObj.IssueId).Return("invalid data", nil)
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			cache := &GCacheIssueCache{
				cache: mockCache,
			}
			tt.setupmocks(mockCache)
			result, err := cache.GetIssueByID(ctx, tt.issue.IssueId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, tt.issue.IssueId, result.IssueId)
					assert.Equal(t, tt.issue.ProjectId, result.ProjectId)
				}
			}
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_DeleteIssue(t *testing.T) {
	ctx := context.Background()
	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name       string
		issue      *issuepb.Issue
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:  "delete issue success",
			issue: issueObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Remove", issueObj.IssueId).Return(true)
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			cache := &GCacheIssueCache{
				cache: mockCache,
			}
			tt.setupmocks(mockCache)
			err := cache.DeleteIssue(ctx, tt.issue.IssueId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockCache.AssertExpectations(t)
		})
	}
}
