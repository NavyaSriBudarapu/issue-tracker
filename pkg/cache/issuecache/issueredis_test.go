package issuecache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"

	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

func TestSetIssue(t *testing.T) {
	ctx := context.Background()

	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name      string
		issue     *issuepb.Issue
		mocksetup func(mock redismock.ClientMock, issue *issuepb.Issue)
		wantErr   bool
	}{
		{
			name:  "successfully set issue in redis",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issue.IssueId
				data, _ := json.Marshal(issue)
				mock.ExpectSet(key, data, defaultTTL).SetVal("OK")
			},
			wantErr: false,
		},
		{
			name:  "redis set fails",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issue.IssueId
				data, _ := json.Marshal(issue)
				mock.ExpectSet(key, data, defaultTTL).SetErr(fmt.Errorf("redis set error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewIssueRedisCache(db)

			tt.mocksetup(mock, tt.issue)
			err := cache.SetIssue(ctx, tt.issue)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetIssueByID(t *testing.T) {
	ctx := context.Background()

	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name      string
		issue     *issuepb.Issue
		mocksetup func(mock redismock.ClientMock, issue *issuepb.Issue)
		wantErr   bool
	}{
		{
			name:  "get issue success",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				jsonData, _ := json.Marshal(issue)
				mock.ExpectGet(key).SetVal(string(jsonData))
			},
			wantErr: false,
		},
		{
			name:  "get issue failed",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				mock.ExpectGet(key).SetErr(fmt.Errorf("failed to get"))
			},
			wantErr: true,
		},
		{
			name:  "unmarshal fail",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				mock.ExpectGet(key).SetVal("invalid data")
			},
			wantErr: true,
		}, {
			name:  "redis nil",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				mock.ExpectGet(key).RedisNil()
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewIssueRedisCache(db)
			tt.mocksetup(mock, tt.issue)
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
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeleteIssue(t *testing.T) {
	ctx := context.Background()

	issueObj := &issuepb.Issue{
		IssueId:    "i123",
		Status:     issuepb.IssueStatus_ASSIGNED,
		ProjectId:  "p001",
		AssigneeId: "u001",
	}

	tests := []struct {
		name      string
		issue     *issuepb.Issue
		mocksetup func(mock redismock.ClientMock, issue *issuepb.Issue)
		wantErr   bool
	}{
		{
			name:  "delete issue success",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				mock.ExpectDel(key).SetVal(1)
			},
			wantErr: false,
		},
		{
			name:  "delete issue failed",
			issue: issueObj,
			mocksetup: func(mock redismock.ClientMock, issue *issuepb.Issue) {
				key := issueCacheKeyPrefix + issueObj.IssueId
				mock.ExpectDel(key).SetErr(fmt.Errorf("failed to delete"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewIssueRedisCache(db)
			tt.mocksetup(mock, tt.issue)
			err := cache.DeleteIssue(ctx, tt.issue.IssueId)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
