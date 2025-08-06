package repositoryuser

import (
	"context"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

type UserRepository interface {
	Create(ctx context.Context, user *userpb.User) (*userpb.User, error)
	GetByID(ctx context.Context, id string) (*userpb.User, error)
	GetByEmail(ctx context.Context, email string) (*userpb.User, error)
	List(ctx context.Context) ([]*userpb.User, error)
	Update(ctx context.Context, user *userpb.User) (*userpb.User, error)
	Delete(ctx context.Context, id string) (*userpb.User, error)
}
