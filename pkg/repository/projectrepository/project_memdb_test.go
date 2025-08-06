package projectrepository

import (
	"context"
	"testing"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/assert"
)

func newTestProjectRepo() *MemDbProjectRepo {
	return NewMemDbProjectRepo()
}

func TestMemDbProjectRepo_CreateAndGetByID(t *testing.T) {
	repo := newTestProjectRepo()
	ctx := context.Background()

	project := &projectpb.Project{
		ProjectId:   "p1",
		Name:        "Test Project",
		Description: "Desc",
	}

	created, err := repo.Create(ctx, project)
	assert.NoError(t, err)
	assert.Equal(t, "p1", created.ProjectId)

	got, err := repo.GetByID(ctx, "p1")
	assert.NoError(t, err)
	assert.Equal(t, "Test Project", got.Name)
}

func TestMemDbProjectRepo_List(t *testing.T) {
	repo := newTestProjectRepo()
	ctx := context.Background()

	projects := []*projectpb.Project{
		{ProjectId: "p1", Name: "One"},
		{ProjectId: "p2", Name: "Two"},
	}

	for _, p := range projects {
		_, _ = repo.Create(ctx, p)
	}

	list, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestMemDbProjectRepo_Update(t *testing.T) {
	repo := newTestProjectRepo()
	ctx := context.Background()

	project := &projectpb.Project{
		ProjectId:   "p1",
		Name:        "Old Name",
		Description: "Old Desc",
	}
	_, _ = repo.Create(ctx, project)

	project.Name = "New Name"
	project.Description = "Updated Desc"

	updated, err := repo.Update(ctx, project)
	assert.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)

	got, _ := repo.GetByID(ctx, "p1")
	assert.Equal(t, "Updated Desc", got.Description)
}

func TestMemDbProjectRepo_Delete(t *testing.T) {
	repo := newTestProjectRepo()
	ctx := context.Background()

	project := &projectpb.Project{
		ProjectId:   "p1",
		Name:        "To Be Deleted",
		Description: "Will vanish",
	}
	_, _ = repo.Create(ctx, project)

	deleted, err := repo.Delete(ctx, "p1")
	assert.NoError(t, err)
	assert.Equal(t, "To Be Deleted", deleted.Name)

	_, err = repo.GetByID(ctx, "p1")
	assert.Error(t, err)
}
