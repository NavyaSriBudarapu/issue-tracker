package usercache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/gcachemocks"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/stretchr/testify/assert"
)

func TestGCache_SetUser(t *testing.T) {
	userObj := &userpb.User{
		UserId:       "u001",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}
	ctx := context.Background()

	tests := []struct {
		name       string
		user       *userpb.User
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name: "set user success",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(userObj)
				mock.On("Set", userObj.UserId, jsonData).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "set user failed",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(userObj)
				mock.On("Set", userObj.UserId, jsonData).Return(fmt.Errorf("set failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			tt.setupmocks(mockCache) // Setup the expectation

			cache := &GCacheUserCache{cache: mockCache}
			err := cache.SetUser(ctx, tt.user)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_GetUserByID(t *testing.T) {
	userObj := &userpb.User{
		UserId:       "u001",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}
	ctx := context.Background()

	tests := []struct {
		name       string
		user       *userpb.User
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name: "get success",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				jsonData, _ := json.Marshal(userObj)
				mock.On("Get", userObj.UserId).Return(jsonData, nil)
			},
			wantErr: false,
		},
		{
			name: "cache miss returns nil, nil",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", userObj.UserId).Return(nil, fmt.Errorf("not found"))
			},
			wantErr: false,
		},
		{
			name: "unmarshal fail",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", userObj.UserId).Return([]byte("invalid data"), nil)
			},
			wantErr: true,
		},
		{
			name: "type mismatch",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				mock.On("Get", userObj.UserId).Return("not a []byte", nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			tt.setupmocks(mockCache)

			cache := &GCacheUserCache{cache: mockCache}
			result, err := cache.GetUserByID(ctx, tt.user.UserId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, tt.user.UserId, result.UserId)
					assert.Equal(t, tt.user.EmailAddress, result.EmailAddress)
				} else {
					assert.Nil(t, result)
				}
			}

			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_DeleteUser(t *testing.T) {
	userObj := &userpb.User{
		UserId:       "u001",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}
	ctx := context.Background()

	tests := []struct {
		name       string
		user       *userpb.User
		setupmocks func(mock *gcachemocks.MockGCache)
		wantErr    bool
	}{
		{
			name: "delete success",
			user: userObj,
			setupmocks: func(mock *gcachemocks.MockGCache) {
				// jsonData, _ := json.Marshal(userObj)
				mock.On("Remove", userObj.UserId).Return(true)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCache := new(gcachemocks.MockGCache)
			tt.setupmocks(mockCache)

			cache := &GCacheUserCache{cache: mockCache}
			err := cache.DeleteUser(ctx, tt.user.UserId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockCache.AssertExpectations(t)
		})
	}
}

func TestGCache_SetUser_Success(t *testing.T) {
	mockCache := new(gcachemocks.MockGCache)
	cache := &GCacheUserCache{cache: mockCache}

	user := &userpb.User{
		UserId:       "u001",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}
	ctx := context.Background()

	// Expectation for cache.Set
	expectedJSON, _ := json.Marshal(user)
	mockCache.On("Set", user.UserId, expectedJSON).Return(nil)

	err := cache.SetUser(ctx, user)
	assert.NoError(t, err)

	mockCache.AssertExpectations(t)
}

func TestGCache_GetUserByID_Success(t *testing.T) {
	mockCache := new(gcachemocks.MockGCache)
	cache := &GCacheUserCache{cache: mockCache}

	user := &userpb.User{
		UserId:       "u001",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}
	ctx := context.Background()

	// Prepare expected marshaled JSON
	expectedJSON, _ := json.Marshal(user)

	// Expectation for cache.Get
	mockCache.On("Get", user.UserId).Return(expectedJSON, nil)

	result, err := cache.GetUserByID(ctx, user.UserId)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.UserId, result.UserId)
	assert.Equal(t, user.EmailAddress, result.EmailAddress)

	mockCache.AssertExpectations(t)
}

func TestGCache_DeleteUser_Success(t *testing.T) {
	mockCache := new(gcachemocks.MockGCache)
	cache := &GCacheUserCache{cache: mockCache}

	userID := "u001"
	ctx := context.Background()

	mockCache.On("Remove", userID).Return(true)

	err := cache.DeleteUser(ctx, userID)

	assert.NoError(t, err)
	mockCache.AssertExpectations(t)
}
