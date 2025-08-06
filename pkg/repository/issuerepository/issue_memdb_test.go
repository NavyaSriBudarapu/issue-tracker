package issuerepository

import (
	"context"
	"testing"

	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/stretchr/testify/assert"
)

func newTestIssueRepo() *MemDbIssueRepo {
	return NewMemDbIssueRepo()
}

func TestMemDbIssueRepo_CreateAndGetByID(t *testing.T) {
	repo := newTestIssueRepo()
	ctx := context.Background()

	issue := &issuepb.Issue{
		IssueId:   "i1",
		Summary:   "Fix bug",
		ProjectId: "p1",
	}

	created, err := repo.Create(ctx, issue)
	assert.NoError(t, err)
	assert.Equal(t, "i1", created.IssueId)

	got, err := repo.GetByID(ctx, "i1")
	assert.NoError(t, err)
	assert.Equal(t, "Fix bug", got.Summary)
}

func TestMemDbIssueRepo_List(t *testing.T) {
	repo := newTestIssueRepo()
	ctx := context.Background()

	issues := []*issuepb.Issue{
		{IssueId: "i1", Summary: "One"},
		{IssueId: "i2", Summary: "Two"},
	}

	for _, iss := range issues {
		_, _ = repo.Create(ctx, iss)
	}

	_, err := repo.List(ctx)
	assert.NoError(t, err)
}

func TestMemDbIssueRepo_Update(t *testing.T) {
	repo := newTestIssueRepo()
	ctx := context.Background()

	// 1. Create an issue, update it successfully
	issue := &issuepb.Issue{
		IssueId:   "i1",
		Summary:   "Old Summary",
		ProjectId: "p1",
	}
	_, err := repo.Create(ctx, issue)
	assert.NoError(t, err)

	issue.Summary = "Updated Summary"
	updated, err := repo.Update(ctx, issue)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Summary", updated.Summary)

	got, err := repo.GetByID(ctx, "i1")
	assert.NoError(t, err)
	assert.Equal(t, "i1", got.IssueId)

	// 2. Try to update a non-existing issue
	nonExistIssue := &issuepb.Issue{
		IssueId:   "nonexistent",
		Summary:   "Should not update",
		ProjectId: "p1",
	}

	updated, err = repo.Update(ctx, nonExistIssue)
	assert.Nil(t, updated)
	assert.EqualError(t, err, "cannot find issue")
}

func TestMemDbIssueRepo_Delete(t *testing.T) {
	repo := newTestIssueRepo()
	ctx := context.Background()

	// 1. Create and delete existing issue successfully
	issue := &issuepb.Issue{
		IssueId:   "i1",
		Summary:   "To be deleted",
		ProjectId: "p1",
	}
	_, err := repo.Create(ctx, issue)
	assert.NoError(t, err)

	deleted, err := repo.Delete(ctx, "i1")
	assert.NoError(t, err)
	assert.Equal(t, "To be deleted", deleted.Summary)

	// Confirm it's actually deleted
	_, err = repo.GetByID(ctx, "i1")
	assert.Error(t, err)

	// 2. Try to delete a non-existing issue
	deleted, err = repo.Delete(ctx, "nonexistent-id")
	assert.Nil(t, deleted)
	assert.EqualError(t, err, "cannot find issue")
}
