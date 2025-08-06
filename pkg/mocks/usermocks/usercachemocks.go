package usermocks

import (
	"context"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/stretchr/testify/mock"
)

type MockUserCache struct {
	mock.Mock
}

func (m *MockUserCache) GetUserByID(ctx context.Context, id string) (*userpb.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*userpb.User), args.Error(1)
}

func (m *MockUserCache) SetUser(ctx context.Context, user *userpb.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserCache) DeleteUser(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
