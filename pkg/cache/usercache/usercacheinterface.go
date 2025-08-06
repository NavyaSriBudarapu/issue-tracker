package usercache

import (
	"context"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

type UserCacheInterface interface {
	GetUserByID(ctx context.Context, id string) (*userpb.User, error)
	SetUser(ctx context.Context, user *userpb.User) error
	DeleteUser(ctx context.Context, id string) error
}
