package usermocks

import (
	"context"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/stretchr/testify/mock"
)

type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) Create(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(*userpb.User), args.Error(1)
}

func (m *MockUserRepo) GetByID(ctx context.Context, id string) (*userpb.User, error) {
	args := m.Called(ctx, id)
	if u, ok := args.Get(0).(*userpb.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepo) GetByEmail(ctx context.Context, email string) (*userpb.User, error) {
	args := m.Called(ctx, email)
	if u, ok := args.Get(0).(*userpb.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepo) List(ctx context.Context) ([]*userpb.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*userpb.User), args.Error(1)
}

func (m *MockUserRepo) Update(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(*userpb.User), args.Error(1)
}

func (m *MockUserRepo) Delete(ctx context.Context, id string) (*userpb.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*userpb.User), args.Error(1)
}
