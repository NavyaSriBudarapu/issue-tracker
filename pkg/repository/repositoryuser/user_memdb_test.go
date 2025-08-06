package repositoryuser

import (
	"context"
	"testing"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/stretchr/testify/assert"
)

func newTestRepo() *MemDbUserRepo {
	return NewMemDbUserRepo()
}

func TestMemDbUserRepo_CreateAndGetByID(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u1",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	created, err := repo.Create(ctx, user)
	assert.NoError(t, err)
	assert.Equal(t, "u1", created.UserId)

	fetched, err := repo.GetByID(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "Navya", fetched.FirstName)
}

func TestMemDbUserRepo_GetByEmail(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u2",
		FirstName:    "Test",
		LastName:     "Email",
		EmailAddress: "test@example.com",
	}
	_, _ = repo.Create(ctx, user)

	got, err := repo.GetByEmail(ctx, "test@example.com")
	assert.NoError(t, err)
	assert.Equal(t, "u2", got.UserId)
}

func TestMemDbUserRepo_List(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	users := []*userpb.User{
		{UserId: "u1", FirstName: "A", EmailAddress: "a@example.com"},
		{UserId: "u2", FirstName: "B", EmailAddress: "b@example.com"},
	}
	for _, u := range users {
		_, _ = repo.Create(ctx, u)
	}

	list, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestMemDbUserRepo_Update(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u3",
		FirstName:    "Old",
		LastName:     "Name",
		EmailAddress: "old@example.com",
	}
	_, _ = repo.Create(ctx, user)

	user.FirstName = "New"
	user.EmailAddress = "new@example.com"
	updated, err := repo.Update(ctx, user)
	assert.NoError(t, err)
	assert.Equal(t, "New", updated.FirstName)

	fetched, _ := repo.GetByID(ctx, "u3")
	assert.Equal(t, "new@example.com", fetched.EmailAddress)
}

func TestMemDbUserRepo_Delete(t *testing.T) {
	repo := newTestRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u4",
		FirstName:    "ToDelete",
		EmailAddress: "delete@example.com",
	}
	_, _ = repo.Create(ctx, user)

	deleted, err := repo.Delete(ctx, "u4")
	assert.NoError(t, err)
	assert.Equal(t, "ToDelete", deleted.FirstName)

	_, err = repo.GetByID(ctx, "u4")
	assert.Error(t, err)
}
