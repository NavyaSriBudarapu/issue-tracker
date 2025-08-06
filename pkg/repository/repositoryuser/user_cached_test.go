package repositoryuser

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/issuemocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/usermocks"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

func TestCreateCachedRepo(t *testing.T) {
	ctx := context.Background()
	inputUser := &userpb.User{
		UserId:       "u123",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	tests := []struct {
		name       string
		input      *userpb.User
		setupMocks func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name:  "create user success and cache set success",
			input: inputUser,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache) {
				// Mock database Create operation
				repo.On("Create", mock.Anything, inputUser).Return(inputUser, nil)
				// Mock cache SetUser operation
				cache.On("SetUser", mock.Anything, inputUser).Return(nil)
			},
			wantErr: false,
		},
		{
			name:  "create user fails in db",
			input: inputUser,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache) {
				// Mock database Create failure
				repo.On("Create", mock.Anything, inputUser).Return((*userpb.User)(nil), fmt.Errorf("db failure"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize all mocks
			mockRepo := new(usermocks.MockUserRepo)
			mockCache := new(usermocks.MockUserCache)
			mockIssueRepo := new(issuemocks.MockIssueRepo)   // Add IssueRepo mock
			mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock

			// Set up mock behaviors
			tt.setupMocks(mockRepo, mockCache, mockIssueRepo, mockIssueCache)

			// Pass all dependencies to NewCachedUserRepo
			repo := NewCachedUserRepo(mockRepo, mockCache, mockIssueRepo, mockIssueCache)

			// Call the Create method and check results
			res, err := repo.Create(ctx, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.input, res)
			}

			// Verify expectations
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockIssueRepo.AssertExpectations(t)  // Ensure no unexpected calls
			mockIssueCache.AssertExpectations(t) // Ensure no unexpected calls
		})
	}
}

func TestGetByID(t *testing.T) {
	ctx := context.Background()
	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navyasri@gmail.com",
	}

	tests := []struct {
		name       string
		user       *userpb.User
		setupMocks func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache)
		wantErr    bool
	}{
		{
			name: "cache hit",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache) {
				// Cache hit scenario
				cache.On("GetUserByID", mock.Anything, userObj.UserId).Return(userObj, nil)
			},
			wantErr: false,
		},
		{
			name: "cache miss then fall to db and then set",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache) {
				// Cache miss
				cache.On("GetUserByID", mock.Anything, userObj.UserId).Return((*userpb.User)(nil), fmt.Errorf("cache miss"))
				// Fetch from DB
				repo.On("GetByID", mock.Anything, userObj.UserId).Return(userObj, nil)
				// Set user in cache after fetching from DB
				cache.On("SetUser", mock.Anything, userObj).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "getting from db fail",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo, issueCache *issuemocks.MockIssueCache) {
				// Cache miss
				cache.On("GetUserByID", mock.Anything, userObj.UserId).Return((*userpb.User)(nil), fmt.Errorf("cache miss"))
				// DB call fails
				repo.On("GetByID", mock.Anything, userObj.UserId).Return((*userpb.User)(nil), fmt.Errorf("db error"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize all required mocks
			mockRepo := new(usermocks.MockUserRepo)
			mockCache := new(usermocks.MockUserCache)
			mockIssueRepo := new(issuemocks.MockIssueRepo)   // Add IssueRepo mock as dependency
			mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock as dependency

			// Setup mock behaviors
			tt.setupMocks(mockRepo, mockCache, mockIssueRepo, mockIssueCache)

			// Pass all mocks to NewCachedUserRepo
			repo := NewCachedUserRepo(mockRepo, mockCache, mockIssueRepo, mockIssueCache)

			// Call GetByID and validate the results
			got, err := repo.GetByID(ctx, tt.user.UserId)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.user.UserId, got.UserId)
			}

			// Assert expected calls
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockIssueRepo.AssertExpectations(t)  // No specific calls expected, but ensures no unexpected calls
			mockIssueCache.AssertExpectations(t) // No specific calls expected, but ensures no unexpected calls
		})
	}
}

func TestGetByEmail(t *testing.T) {
	mockCache := new(usermocks.MockUserCache)
	mockRepo := new(usermocks.MockUserRepo)
	mockIssueRepo := new(issuemocks.MockIssueRepo)   // Add IssueRepo mock as dependency
	mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock as dependency

	repo := CachedUserRepo{mockRepo, mockCache, mockIssueRepo, mockIssueCache}
	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}

	mockRepo.On("GetByEmail", mock.Anything, userObj.EmailAddress).Return(userObj, nil)
	res, err := repo.GetByEmail(context.Background(), userObj.EmailAddress)

	assert.NoError(t, err)
	assert.NotNil(t, res)
	mockRepo.AssertExpectations(t)
}

func TestGetByEmail_Fail(t *testing.T) {
	mockCache := new(usermocks.MockUserCache)
	mockRepo := new(usermocks.MockUserRepo)
	mockIssueRepo := new(issuemocks.MockIssueRepo) // Add IssueRepo mock as dependency
	mockIssueCache := new(issuemocks.MockIssueCache)

	repo := CachedUserRepo{mockRepo, mockCache, mockIssueRepo, mockIssueCache}
	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}

	mockRepo.On("GetByEmail", mock.Anything, userObj.EmailAddress).Return((*userpb.User)(nil), fmt.Errorf("get by email fialed"))
	res, err := repo.GetByEmail(context.Background(), userObj.EmailAddress)

	assert.Error(t, err)
	assert.Nil(t, res)
	mockRepo.AssertExpectations(t)
}

func TestList(t *testing.T) {
	mockRepo := new(usermocks.MockUserRepo)
	mockCache := new(usermocks.MockUserCache)
	mockIssueRepo := new(issuemocks.MockIssueRepo)   // Add IssueRepo mock as dependency
	mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock as dependency

	users := []*userpb.User{
		{UserId: "12", FirstName: "navya", LastName: "budarapu", EmailAddress: "navyabudarapu@gmail.com"},
		{UserId: "23", FirstName: "Sravya", LastName: "budarapu", EmailAddress: "sravyabudarau@gmail.com"},
	}

	mockRepo.On("List", mock.Anything).Return([]*userpb.User{
		{UserId: "12", FirstName: "navya", LastName: "budarapu", EmailAddress: "navyabudarapu@gmail.com"},
		{UserId: "23", FirstName: "Sravya", LastName: "budarapu", EmailAddress: "sravyabudarau@gmail.com"},
	}, nil)

	repo := NewCachedUserRepo(mockRepo, mockCache, mockIssueRepo, mockIssueCache)

	userslist, err := repo.List(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, users, userslist)
	mockRepo.AssertExpectations(t)
}

func TestUpdate(t *testing.T) {
	ctx := context.Background()
	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navyasri@gmail.com",
	}

	tests := []struct {
		name       string
		user       *userpb.User
		setupmocks func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache)
		wantErr    bool
	}{
		{
			name: "repo update and cache delete then set",
			user: userObj,
			setupmocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache) {
				repo.On("Update", mock.Anything, userObj).Return(userObj, nil)
				cache.On("DeleteUser", mock.Anything, userObj.UserId).Return(nil)
				cache.On("SetUser", mock.Anything, userObj).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "updating in db fail",
			user: userObj,
			setupmocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache) {
				repo.On("Update", mock.Anything, userObj).Return((*userpb.User)(nil), fmt.Errorf("cache miss"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			mockCache := new(usermocks.MockUserCache)
			mockIssueRepo := new(issuemocks.MockIssueRepo)   // Add IssueRepo mock as dependency
			mockIssueCache := new(issuemocks.MockIssueCache) // Add IssueCache mock as dependency

			tt.setupmocks(mockRepo, mockCache)

			repo := NewCachedUserRepo(mockRepo, mockCache, mockIssueRepo, mockIssueCache)
			got, err := repo.Update(ctx, tt.user)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.user.UserId, got.UserId)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	userObj := &userpb.User{
		FirstName:    "navya sri",
		LastName:     "budarapu",
		UserId:       "u123",
		EmailAddress: "navyasri@gmail.com",
	}

	tests := []struct {
		name       string
		user       *userpb.User
		setupMocks func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo)
		wantErr    bool
		errorMsg   string
	}{
		{
			name: "delete success",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo) {
				// Mock GetByID to fetch the user
				repo.On("GetByID", mock.Anything, userObj.UserId).Return(userObj, nil)

				// Mock GetIssueIDsByAssigneeID to return no related issues
				issueRepo.On("GetIssueIDsByAssigneeID", mock.Anything, userObj.UserId).Return([]string{}, nil)

				// Mock Delete to remove the user
				repo.On("Delete", mock.Anything, userObj.UserId).Return(userObj, nil)

				// Mock DeleteUser on cache
				cache.On("DeleteUser", mock.Anything, userObj.UserId).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "delete fails - user assigned to issues",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo) {
				// Mock GetByID to fetch the user
				repo.On("GetByID", mock.Anything, userObj.UserId).Return(userObj, nil)

				// Mock GetIssueIDsByAssigneeID to return related issues
				issueRepo.On("GetIssueIDsByAssigneeID", mock.Anything, userObj.UserId).Return([]string{"issue1", "issue2"}, nil)
			},
			wantErr:  true,
			errorMsg: "user u123 is assigned to issues and cannot be deleted",
		},
		{
			name: "db delete fails",
			user: userObj,
			setupMocks: func(repo *usermocks.MockUserRepo, cache *usermocks.MockUserCache, issueRepo *issuemocks.MockIssueRepo) {
				// Mock GetByID to fetch the user
				repo.On("GetByID", mock.Anything, userObj.UserId).Return(userObj, nil)

				// Mock GetIssueIDsByAssigneeID to return no related issues
				issueRepo.On("GetIssueIDsByAssigneeID", mock.Anything, userObj.UserId).Return([]string{}, nil)

				// Mock Delete to simulate a database error
				repo.On("Delete", mock.Anything, userObj.UserId).Return((*userpb.User)(nil), fmt.Errorf("db delete failed"))
			},
			wantErr:  true,
			errorMsg: "failed to delete user: db delete failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize all required mocks
			mockCache := new(usermocks.MockUserCache)
			mockRepo := new(usermocks.MockUserRepo)
			mockIssueRepo := new(issuemocks.MockIssueRepo)

			// Setup mocks
			tt.setupMocks(mockRepo, mockCache, mockIssueRepo)

			// Initialize CachedUserRepo with dependencies
			repo := CachedUserRepo{
				dbRepo:    mockRepo,
				userCache: mockCache,
				issueRepo: mockIssueRepo,
			}

			// Call Delete and validate results
			res, err := repo.Delete(ctx, tt.user.UserId)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			}

			// Verify expectations
			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockIssueRepo.AssertExpectations(t)
		})
	}
}
