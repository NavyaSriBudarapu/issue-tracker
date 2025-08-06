package issuerepository

import (
	"context"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/stretchr/testify/assert"
)

func TestInMemoryIssueRepo_CreateAndGetByID(t *testing.T) {
	repo := NewInMemoryIssueRepo()
	ctx := context.Background()

	iss := &issue.Issue{
		IssueId:   "i1",
		ProjectId: "p1",
	}

	created, err := repo.Create(ctx, iss)
	assert.NoError(t, err)
	assert.Equal(t, iss, created)

	found, err := repo.GetByID(ctx, "i1")
	assert.NoError(t, err)
	assert.Equal(t, iss, found)

	_, err = repo.GetByID(ctx, "nonexistent")
	assert.Error(t, err)
	assert.EqualError(t, err, "issue not found")
}

func TestInMemoryIssueRepo_List(t *testing.T) {
	repo := NewInMemoryIssueRepo()
	ctx := context.Background()

	iss1 := &issue.Issue{IssueId: "i1", ProjectId: "p1"}
	iss2 := &issue.Issue{IssueId: "i2", ProjectId: "p2"}

	repo.Create(ctx, iss1)
	repo.Create(ctx, iss2)

	list, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestInMemoryIssueRepo_Update(t *testing.T) {
	repo := NewInMemoryIssueRepo()
	ctx := context.Background()

	iss := &issue.Issue{IssueId: "i1", Summary: "Old Title"}
	repo.Create(ctx, iss)

	// Update title
	updatedIssue := &issue.Issue{IssueId: "i1", Summary: "New Title"}
	updated, err := repo.Update(ctx, updatedIssue)
	assert.NoError(t, err)
	assert.Equal(t, "New Title", updated.Summary)

	// Try updating a non-existent issue
	fakeIssue := &issue.Issue{IssueId: "fake"}
	_, err = repo.Update(ctx, fakeIssue)
	assert.Error(t, err)
	assert.EqualError(t, err, "issue not found")
}

func TestInMemoryIssueRepo_Delete(t *testing.T) {
	repo := NewInMemoryIssueRepo()
	ctx := context.Background()

	iss := &issue.Issue{IssueId: "i1", Summary: "To be deleted"}
	repo.Create(ctx, iss)

	deleted, err := repo.Delete(ctx, "i1")
	assert.NoError(t, err)
	assert.Equal(t, "i1", deleted.IssueId)

	// Try deleting again
	_, err = repo.Delete(ctx, "i1")
	assert.Error(t, err)
	assert.EqualError(t, err, "issue not found")
}
