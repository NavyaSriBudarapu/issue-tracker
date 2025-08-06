package repositoryuser

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

func TestInMemoryUserRepo_CreateAndGetByID(t *testing.T) {
	repo := NewInMemoryUserRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u1",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	created, err := repo.Create(ctx, user)
	assert.NoError(t, err)
	assert.Equal(t, user, created)

	found, err := repo.GetByID(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, user, found)

	_, err = repo.GetByID(ctx, "doesnotexist")
	assert.Error(t, err)
}

func TestInMemoryUserRepo_GetByEmail(t *testing.T) {
	repo := NewInMemoryUserRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u2",
		FirstName:    "Test",
		LastName:     "User",
		EmailAddress: "test@abc.com",
	}
	repo.Create(ctx, user)

	found, err := repo.GetByEmail(ctx, "test@abc.com")
	assert.NoError(t, err)
	assert.Equal(t, user, found)

	_, err = repo.GetByEmail(ctx, "nope@abc.com")
	assert.Error(t, err)
}

func TestInMemoryUserRepo_List(t *testing.T) {
	repo := NewInMemoryUserRepo()
	ctx := context.Background()

	user1 := &userpb.User{UserId: "u1", EmailAddress: "1@abc.com"}
	user2 := &userpb.User{UserId: "u2", EmailAddress: "2@abc.com"}

	repo.Create(ctx, user1)
	repo.Create(ctx, user2)

	users, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, users, 2)
}

func TestInMemoryUserRepo_Update(t *testing.T) {
	repo := NewInMemoryUserRepo()
	ctx := context.Background()

	user := &userpb.User{
		UserId:       "u3",
		FirstName:    "Old",
		EmailAddress: "old@example.com",
	}
	repo.Create(ctx, user)

	updatedUser := &userpb.User{
		UserId:       "u3",
		FirstName:    "New",
		EmailAddress: "new@example.com",
	}

	updated, err := repo.Update(ctx, updatedUser)
	assert.NoError(t, err)
	assert.Equal(t, "New", updated.FirstName)

	_, err = repo.Update(ctx, &userpb.User{UserId: "unknown"})
	assert.Error(t, err)
}

func TestInMemoryUserRepo_Delete(t *testing.T) {
	repo := NewInMemoryUserRepo()
	ctx := context.Background()

	user := &userpb.User{UserId: "u4", EmailAddress: "del@abc.com"}
	repo.Create(ctx, user)

	deleted, err := repo.Delete(ctx, "u4")
	assert.NoError(t, err)
	assert.Equal(t, user, deleted)

	_, err = repo.Delete(ctx, "u4") // already deleted
	assert.Error(t, err)
}
