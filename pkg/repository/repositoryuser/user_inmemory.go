package repositoryuser

import (
	"context"
	"errors"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

type InMemoryUserRepo struct {
	data map[string]*userpb.User
}

// constructor
func NewInMemoryUserRepo() *InMemoryUserRepo {
	userRepo := &InMemoryUserRepo{
		data: make(map[string]*userpb.User),
	}

	return userRepo
}

func (r *InMemoryUserRepo) Create(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	r.data[u.UserId] = u
	return u, nil
}

func (r *InMemoryUserRepo) GetByID(ctx context.Context, id string) (*userpb.User, error) {
	u, ok := r.data[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (r *InMemoryUserRepo) GetByEmail(ctx context.Context, email string) (*userpb.User, error) {
	for _, u := range r.data {
		if u.EmailAddress == email {
			return u, nil
		}
	}
	return nil, errors.New("user not found by email")
}

func (r *InMemoryUserRepo) List(ctx context.Context) ([]*userpb.User, error) {
	users := make([]*userpb.User, 0, len(r.data))
	for _, u := range r.data {
		users = append(users, u)
	}
	return users, nil
}

func (r *InMemoryUserRepo) Update(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	if _, ok := r.data[u.UserId]; !ok {
		return nil, errors.New("user not found")
	}
	r.data[u.UserId] = u
	return u, nil
}

func (r *InMemoryUserRepo) Delete(ctx context.Context, id string) (*userpb.User, error) {
	u, ok := r.data[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	delete(r.data, id)
	return u, nil
}
