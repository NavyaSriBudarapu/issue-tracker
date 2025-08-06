package usermocks

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
)

type MockUserServiceClient struct {
	mock.Mock
}

func (m *MockUserServiceClient) CreateUser(ctx context.Context, in *user.CreateUserRequest, opts ...grpc.CallOption) (*user.CreateUserResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*user.CreateUserResponse)
	return resp, args.Error(1)
}

func (m *MockUserServiceClient) GetUser(ctx context.Context, in *user.GetUserRequest, opts ...grpc.CallOption) (*user.GetUserResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*user.GetUserResponse)
	return resp, args.Error(1)
}

func (m *MockUserServiceClient) ListUsers(ctx context.Context, in *user.ListUsersRequest, opts ...grpc.CallOption) (*user.ListUsersResponse, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*user.ListUsersResponse)
	return resp, args.Error(1)
}

func (m *MockUserServiceClient) UpdateUser(ctx context.Context, in *user.UpdateUserRequest, opts ...grpc.CallOption) (*user.User, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*user.User)
	return resp, args.Error(1)
}

func (m *MockUserServiceClient) DeleteUser(ctx context.Context, in *user.DeleteUserRequest, opts ...grpc.CallOption) (*user.User, error) {
	args := m.Called(ctx, in)
	resp, _ := args.Get(0).(*user.User)
	return resp, args.Error(1)
}
