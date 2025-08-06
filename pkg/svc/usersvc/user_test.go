package usersvc

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/usermocks"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

func TestMain(m *testing.M) {
	if err := loggers.Init(); err != nil {
		panic("failed to init logger: " + err.Error())
	}
	os.Exit(m.Run())
}


func BenchmarkCreateUser(b *testing.B) {
	// Setup
	mockRepo := new(usermocks.MockUserRepo)
	s := &UserServer{UserRepo: mockRepo}

	req := &userpb.CreateUserRequest{
		FirstName:    "Test",
		LastName:     "User",
		EmailAddress: "test@example.com",
	}

	// Prepare mock to always succeed
	mockRepo.On("Create", mock.Anything, mock.Anything).
    Return(&userpb.User{
        UserId:       uuid.NewString(),
        FirstName:    "Test",
        LastName:     "User",
        EmailAddress: "test@example.com",
    }, nil)


	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := s.CreateUser(context.Background(), req)
		if err != nil {
			b.Fatalf("CreateUser failed: %v", err)
		}
	}
}

// == CREATE USER TEST ==

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name          string
		req           *userpb.CreateUserRequest
		setupMocks    func(repo *usermocks.MockUserRepo)
		expectedUser  *userpb.User
		expectError   bool
		errorContains string
	}{
		{
			name: "successfully creates user",
			req: &userpb.CreateUserRequest{
				FirstName:    "Navya sri",
				LastName:     "Budarapu",
				EmailAddress: "navyasribudarapu@gmail.com",
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Create", mock.Anything, mock.MatchedBy(func(u *userpb.User) bool {
					return u.FirstName == "Navya sri" &&
						u.LastName == "Budarapu" &&
						u.EmailAddress == "navyasribudarapu@gmail.com"
				})).Return(&userpb.User{
					UserId:       uuid.New().String(),
					FirstName:    "Navya sri",
					LastName:     "Budarapu",
					EmailAddress: "navyasribudarapu@gmail.com",
				}, nil)
			},
			expectedUser: &userpb.User{
				FirstName:    "Navya sri",
				LastName:     "Budarapu",
				EmailAddress: "navyasribudarapu@gmail.com",
			},
			expectError: false,
		},
		{
			name: "validation failed",
			req:  &userpb.CreateUserRequest{},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				//No mock needed since validation fails before calling repo
			},
			expectedUser:  nil,
			expectError:   true,
			errorContains: "validation failed",
		},
		{
			name: "create user failed",
			req: &userpb.CreateUserRequest{
				FirstName:    "aash",
				LastName:     "challa",
				EmailAddress: "aashchalla@gmail.com",
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Create", mock.Anything, mock.Anything).Return((*userpb.User)(nil), errors.New("create user failed"))
			},
			expectedUser:  nil,
			expectError:   true,
			errorContains: "could not create user",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			server := &UserServer{UserRepo: mockRepo}

			if tc.setupMocks != nil {
				tc.setupMocks(mockRepo)
			}

			resp, err := server.CreateUser(context.Background(), tc.req)

			if tc.expectError {
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
				assert.Nil(t, resp)
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedUser.FirstName, resp.User.FirstName)
				assert.Equal(t, tc.expectedUser.LastName, resp.User.LastName)
				assert.Equal(t, tc.expectedUser.EmailAddress, resp.User.EmailAddress)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestListUsers(t *testing.T) {
	tests := []struct {
		name          string
		setupMocks    func(repo *usermocks.MockUserRepo)
		expectedUser  []*userpb.User
		expectedError bool
		errorContains string
	}{
		{
			name: "successfully lists users",
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("List", mock.Anything).Return([]*userpb.User{
					{UserId: "12", FirstName: "navya", LastName: "budarapu", EmailAddress: "navyabudarapu@gmail.com"},
					{UserId: "23", FirstName: "Sravya", LastName: "budarapu", EmailAddress: "sravyabudarau@gmail.com"},
				}, nil)
			},
			expectedUser: []*userpb.User{
				{UserId: "12", FirstName: "navya", LastName: "budarapu", EmailAddress: "navyabudarapu@gmail.com"},
				{UserId: "23", FirstName: "Sravya", LastName: "budarapu", EmailAddress: "sravyabudarau@gmail.com"},
			},
			expectedError: false,
		},
		{
			name: "list users failed",
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("List", mock.Anything).Return(([]*userpb.User)(nil), errors.New("list users failed"))
			},
			expectedUser:  nil,
			expectedError: true,
			errorContains: "failed to list users",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			server := &UserServer{UserRepo: mockRepo}

			tc.setupMocks(mockRepo)

			resp, err := server.ListUsers(context.Background(), &userpb.ListUsersRequest{})

			if tc.expectedError {
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tc.expectedUser, resp.Users)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

// == GET USER TESTS ==
func TestGetUser(t *testing.T) {
	tests := []struct {
		name          string
		userid        string
		email         string
		req           *userpb.GetUserRequest
		setupMocks    func(repo *usermocks.MockUserRepo)
		expectedUser  *userpb.User
		expectederror bool
		errorcontains string
	}{
		{
			name:   "getbyid success",
			userid: "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
			req: &userpb.GetUserRequest{
				Identifier: &userpb.GetUserRequest_UserId{
					UserId: "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("GetByID", mock.Anything, "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95").Return(&userpb.User{
					UserId:       "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
					FirstName:    "navya",
					LastName:     "budarapu",
					EmailAddress: "navya@email.com",
				}, nil)
			},
			expectedUser: &userpb.User{
				UserId:       "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
				FirstName:    "navya",
				LastName:     "budarapu",
				EmailAddress: "navya@email.com",
			},
			expectederror: false,
		},
		{
			name:   "getbyid failed",
			userid: "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
			req: &userpb.GetUserRequest{
				Identifier: &userpb.GetUserRequest_UserId{
					UserId: "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("GetByID", mock.Anything, "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95").Return((*userpb.User)(nil), errors.New("failed to get user"))
			},
			expectedUser: &userpb.User{
				UserId:       "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
				FirstName:    "navya",
				LastName:     "budarapu",
				EmailAddress: "navya@email.com",
			},
			expectederror: true,
		},
		{
			name:  "get user by email",
			email: "navya@gmail.com",
			req: &userpb.GetUserRequest{
				Identifier: &userpb.GetUserRequest_EmailAddress{
					EmailAddress: "navya@gmail.com",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("GetByEmail", mock.Anything, "navya@gmail.com").Return(&userpb.User{
					UserId:       "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
					FirstName:    "navya",
					LastName:     "budarapu",
					EmailAddress: "navya@gmail.com",
				}, nil)
			},
			expectedUser: &userpb.User{
				UserId:       "b17f0a02-3b8b-4b88-a7d7-dbd206b3dd95",
				FirstName:    "navya",
				LastName:     "budarapu",
				EmailAddress: "navya@gmail.com",
			},
			expectederror: false,
		},
		{
			name: "validation failure",
			req: &userpb.GetUserRequest{
				Identifier: &userpb.GetUserRequest_UserId{
					UserId: "",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {

			},
			expectederror: true,
			errorcontains: "validation failed",
		},
		{
			name:          "default",
			req:           &userpb.GetUserRequest{},
			setupMocks:    func(repo *usermocks.MockUserRepo) {},
			expectederror: true,
			errorcontains: "failed to get user",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			server := &UserServer{
				UserRepo: mockRepo,
			}

			tc.setupMocks(mockRepo)

			resp, err := server.GetUser(context.Background(), tc.req)

			if tc.expectederror {
				assert.Error(t, err)
				if tc.errorcontains != "" {
					assert.Contains(t, err.Error(), tc.errorcontains)
				}
				assert.Nil(t, resp)
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedUser, resp.User)
			}
			mockRepo.AssertExpectations(t)

		})

	}
}

// == UPDATE USER TESTS ==
func TestUpdateUser(t *testing.T) {
	tests := []struct {
		name          string
		req           *userpb.UpdateUserRequest
		expecteduser  *userpb.User
		setupMocks    func(repo *usermocks.MockUserRepo)
		expectedError bool
		errorContains string
	}{
		{
			name: "successfully creates user",
			req: &userpb.UpdateUserRequest{
				User: &userpb.User{
					UserId:       "123",
					FirstName:    "Navya sri",
					LastName:     "Budarapu",
					EmailAddress: "navyasribudarapu@gmail.com",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Update", mock.Anything, mock.MatchedBy(func(u *userpb.User) bool {
					return u.UserId == "123" &&
						u.FirstName == "Navya sri" &&
						u.LastName == "Budarapu" &&
						u.EmailAddress == "navyasribudarapu@gmail.com"
				})).Return(&userpb.User{
					UserId:       "123",
					FirstName:    "Navya sri",
					LastName:     "Budarapu",
					EmailAddress: "navyasribudarapu@gmail.com",
				}, nil)
			},
			expecteduser: &userpb.User{
				UserId:       "123",
				FirstName:    "Navya sri",
				LastName:     "Budarapu",
				EmailAddress: "navyasribudarapu@gmail.com",
			},
			expectedError: false,
		},
		{
			name: "update user failed",
			req: &userpb.UpdateUserRequest{
				User: &userpb.User{
					UserId:       "123",
					FirstName:    "Navya sri",
					LastName:     "Budarapu",
					EmailAddress: "navyasribudarapu@gmail.com",
				},
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Update", mock.Anything, mock.Anything).Return((*userpb.User)(nil), errors.New("update user failed"))
			},
			expecteduser:  nil,
			expectedError: true,
			errorContains: "failed to update user",
		},
		{
			name: "validation failed",
			req: &userpb.UpdateUserRequest{
				User: &userpb.User{
					UserId:       "123",
					FirstName:    "",
					LastName:     "nab",
					EmailAddress: "fgh@gmail.com",
				},
			},
			setupMocks:    func(repo *usermocks.MockUserRepo) {},
			expecteduser:  nil,
			expectedError: true,
			errorContains: "validation failed",
		},
		{
			name:          "nil failure",
			req:           &userpb.UpdateUserRequest{},
			setupMocks:    func(repo *usermocks.MockUserRepo) {},
			expecteduser:  nil,
			expectedError: true,
			errorContains: "all fields are required for update",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			server := &UserServer{UserRepo: mockRepo}

			tc.setupMocks(mockRepo)
			resp, err := server.UpdateUser(context.Background(), tc.req)

			if tc.expectedError {
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
				assert.Nil(t, resp)
			} else {
				assert.NotNil(t, resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expecteduser, resp)
			}
			mockRepo.AssertExpectations(t)
		})
	}

}

// == DELETE USER TESTS ==
func TestDeleteUser(t *testing.T) {
	testid := uuid.NewString()
	tests := []struct {
		name          string
		userid        string
		request       *userpb.DeleteUserRequest
		setupMocks    func(repo *usermocks.MockUserRepo)
		expectedUser  *userpb.User
		expectedError bool
		errorContains string
	}{
		{
			name:   "delete user success",
			userid: testid,
			request: &userpb.DeleteUserRequest{
				UserId: testid,
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Delete", mock.Anything, testid).Return(&userpb.User{
					UserId:       testid,
					FirstName:    "tejomai",
					LastName:     "gouru",
					EmailAddress: "tehgouru@gmail.com",
				}, nil)
			},
			expectedUser: &userpb.User{
				UserId:       testid,
				FirstName:    "tejomai",
				LastName:     "gouru",
				EmailAddress: "tehgouru@gmail.com",
			},
			expectedError: false,
		},
		{
			name:   "delete user failed",
			userid: testid,
			request: &userpb.DeleteUserRequest{
				UserId: testid,
			},
			setupMocks: func(repo *usermocks.MockUserRepo) {
				repo.On("Delete", mock.Anything, testid).Return((*userpb.User)(nil), errors.New("delete user failed"))
			},
			expectedUser:  nil,
			expectedError: true,
			errorContains: "delete user failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(usermocks.MockUserRepo)
			server := &UserServer{
				UserRepo: mockRepo,
			}

			tc.setupMocks(mockRepo)
			resp, err := server.DeleteUser(context.Background(),tc.request)

			if tc.expectedError {
				assert.Error(t, err)
				if tc.errorContains != "" {
					assert.Contains(t, err.Error(), tc.errorContains)
				}
				assert.Nil(t, resp)

			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tc.expectedUser, resp)
			}
			mockRepo.AssertExpectations(t)
		})

	}
}
