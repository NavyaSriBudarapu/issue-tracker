package repositoryuser

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"git.epam.com/go-language-global-mentoring-program/pkg/memdbschema"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/hashicorp/go-memdb"
)

type MemDbUserRepo struct {
	db *memdb.MemDB
	mu sync.RWMutex //to protect concurrent access
}

func NewMemDbUserRepo() *MemDbUserRepo {
	dbSchema := &memdb.DBSchema{
		Tables: map[string]*memdb.TableSchema{
			"user": memdbschema.UserSchema,
		},
	}

	db, err := memdb.NewMemDB(dbSchema)
	if err != nil {
		panic(fmt.Errorf("failed to create memdb: %v", err))
	}

	return &MemDbUserRepo{db: db}
}

func (r *MemDbUserRepo) Create(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	err := txn.Insert("user", u)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	txn.Commit()
	return u, nil
}

func (r *MemDbUserRepo) GetByID(ctx context.Context, id string) (*userpb.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	raw, err := txn.First("user", "id", id)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("user not found")
	}

	user, ok := raw.(*userpb.User)
	if !ok {
		return nil, errors.New("type assertion to *userpb.User failed")
	}
	return user, nil
}

func (r *MemDbUserRepo) GetByEmail(ctx context.Context, email string) (*userpb.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	raw, err := txn.First("user", "email", email)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("user not found")
	}

	user, ok := raw.(*userpb.User)
	if !ok {
		return nil, errors.New("type assertion to *userpb.User failed")
	}
	return user, nil
}

func (r *MemDbUserRepo) List(ctx context.Context) ([]*userpb.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	it, err := txn.Get("user", "id")
	if err != nil {
		return nil, err
	}

	var users []*userpb.User
	for obj := it.Next(); obj != nil; obj = it.Next() {
		user, ok := obj.(*userpb.User)
		if !ok {
			return nil, errors.New("type assertion to *userpb.User failed")
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *MemDbUserRepo) Update(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("user", "id", u.UserId)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("user not found")
	}

	err = txn.Insert("user", u)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	txn.Commit()
	return u, nil
}

func (r *MemDbUserRepo) Delete(ctx context.Context, id string) (*userpb.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("user", "id", id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("user not found")
	}

	user, ok := existing.(*userpb.User)
	if !ok {
		return nil, errors.New("type assertion to *userpb.User failed")
	}

	err = txn.Delete("user", user)
	if err != nil {
		return nil, fmt.Errorf("failed to delete user: %w", err)
	}

	txn.Commit()
	return user, nil
}
