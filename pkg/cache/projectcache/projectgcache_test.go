package projectcache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/gcachemocks"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/assert"
)

func TestGCache_SetProject(t *testing.T) {
	ctx := context.Background()
	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issues",
	}

	tests := []struct {
		name       string
		project    *projectpb.Project
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:    "set project success",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(projectObj)
				mock.On("Set", projectObj.ProjectId, jsonData).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "set project fail",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(projectObj)
				mock.On("Set", projectObj.ProjectId, jsonData).Return(fmt.Errorf("failed to set project"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			tt.setupmocks(mockCache) // Setup the expectation

			cache := &GCacheProjectCache{cache: mockCache}
			err := cache.SetProject(ctx, tt.project)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_GetProjectByID(t *testing.T) {
	ctx := context.Background()
	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issues",
	}

	tests := []struct {
		name       string
		project    *projectpb.Project
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:    "get project success",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(projectObj)
				mock.On("Get", projectObj.ProjectId).Return(jsonData, nil)
			},
			wantErr: false,
		},
		{
			name:    "get project fail",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				// jsonData, _ := json.Marshal(projectObj)
				mock.On("Get", projectObj.ProjectId).Return(nil, fmt.Errorf("failed to set project"))
			},
			wantErr: false,
		},
		{
			name:    "unmarshal fail",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", projectObj.ProjectId).Return([]byte("invalid json"), nil)
			},
			wantErr: true,
		},
		{
			name:    "type mismatch",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", projectObj.ProjectId).Return("invalid data", nil)
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			tt.setupmocks(mockCache) // Setup the expectation

			cache := &GCacheProjectCache{cache: mockCache}
			result, err := cache.GetProjectByID(ctx, tt.project.ProjectId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, tt.project.ProjectId, result.ProjectId)
				}
			}
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_DeleteProject(t *testing.T) {
	ctx := context.Background()
	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issues",
	}

	tests := []struct {
		name       string
		project    *projectpb.Project
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name:    "delete project success",
			project: projectObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Remove", projectObj.ProjectId).Return(true)
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			cache := &GCacheProjectCache{
				cache: mockCache,
			}
			tt.setupmocks(mockCache)
			err := cache.DeleteProject(ctx, tt.project.ProjectId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockCache.AssertExpectations(t)
		})
	}
}
