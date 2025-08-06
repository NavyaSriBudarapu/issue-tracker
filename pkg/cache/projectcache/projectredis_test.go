package projectcache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

func TestSetProject(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		project   *projectpb.Project
		mockSetup func(mock redismock.ClientMock, project *projectpb.Project)
		wantErr   bool
	}{
		{
			name: "successful set",
			project: &projectpb.Project{
				ProjectId:   "p123",
				Name:        "project",
				Description: "description",
			},
			mockSetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + project.ProjectId
				data, _ := json.Marshal(project)
				// Expect Redis SET command with key, marshaled data, and defaultTTL
				mock.ExpectSet(key, data, defaultTTL).SetVal("OK")
			},
			wantErr: false,
		},
		{
			name: "redis set error",
			project: &projectpb.Project{
				ProjectId:   "p456",
				Name:        "project error",
				Description: "description",
			},
			mockSetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + project.ProjectId
				data, _ := json.Marshal(project)
				// Simulate Redis SET failure
				mock.ExpectSet(key, data, defaultTTL).SetErr(fmt.Errorf("redis set failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewProjectRedisCache(db)

			tt.mockSetup(mock, tt.project)

			err := cache.SetProject(ctx, tt.project)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			// Verify all expectations were met (important!)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetProjectByID(t *testing.T) {
	ctx := context.Background()
	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks the issues",
	}

	tests := []struct {
		name      string
		project   *projectpb.Project
		mocksetup func(mock redismock.ClientMock, project *projectpb.Project)
		wantErr   bool
	}{
		{
			name:    "get project success",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				data, _ := json.Marshal(projectObj)
				mock.ExpectGet(key).SetVal(string(data))
			},
			wantErr: false,
		},
		{
			name:    "get project failed",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				mock.ExpectGet(key).SetErr(fmt.Errorf("failed to get project"))
			},
			wantErr: true,
		},
		{
			name:    "unmarshal failed",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				mock.ExpectGet(key).SetVal("invalid json data")
			},
			wantErr: true,
		},
		{
			name:    "the redis nil",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				mock.ExpectGet(key).RedisNil()
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewProjectRedisCache(db)

			tt.mocksetup(mock, tt.project)
			result, err := cache.GetProjectByID(ctx, tt.project.ProjectId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, tt.project.ProjectId, result.ProjectId)
					assert.Equal(t, tt.project.Name, result.Name)
					assert.Equal(t, tt.project.Description, result.Description)
				}

			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})

	}
}

func TestDeleteProject(t *testing.T) {
	ctx := context.Background()
	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks the issues",
	}

	tests := []struct {
		name      string
		project   *projectpb.Project
		mocksetup func(mock redismock.ClientMock, project *projectpb.Project)
		wantErr   bool
	}{
		{
			name:    "delete project success",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				mock.ExpectDel(key).SetVal(1)
			},
			wantErr: false,
		},
		{
			name:    "delete project fails",
			project: projectObj,
			mocksetup: func(mock redismock.ClientMock, project *projectpb.Project) {
				key := projectCacheKeyPrefix + projectObj.ProjectId
				mock.ExpectDel(key).SetErr(fmt.Errorf("failed to delete"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewProjectRedisCache(db)

			tt.mocksetup(mock, tt.project)
			err := cache.DeleteProject(ctx, tt.project.ProjectId)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetProjectByID_Success(t *testing.T) {
	ctx := context.Background()
	db, mock := redismock.NewClientMock()
	cache := NewProjectRedisCache(db)

	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "project ",
		Description: "description",
	}
	key := "project:" + projectObj.ProjectId

	jsonData, _ := json.Marshal(projectObj)
	mock.ExpectGet(key).SetVal(string(jsonData))
	result, err := cache.GetProjectByID(ctx, projectObj.ProjectId)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, projectObj.ProjectId, result.ProjectId)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteProject_Success(t *testing.T) {
	ctx := context.Background()
	db, mock := redismock.NewClientMock()
	cache := NewProjectRedisCache(db)

	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "project ",
		Description: "description",
	}
	key := "project:" + projectObj.ProjectId

	mock.ExpectDel(key).SetVal(1)
	err := cache.DeleteProject(ctx, projectObj.ProjectId)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSetProject_Success(t *testing.T) {
	ctx := context.Background()

	db, mock := redismock.NewClientMock()

	cache := NewProjectRedisCache(db)

	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "project ",
		Description: "description",
	}
	key := "project:" + projectObj.ProjectId

	jsonData, _ := json.Marshal(projectObj)
	mock.ExpectSet(key, jsonData, 24*time.Hour).SetVal("OK")
	err := cache.SetProject(ctx, projectObj)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
