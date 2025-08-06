package projectrepository

import (
	"context"
	"testing"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/assert"
)

func TestInMemoryProjectRepo_CreateAndGetByID(t *testing.T) {
	repo := NewInMemoryProjectRepo()
	ctx := context.Background()

	project := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issues",
	}

	created, err := repo.Create(ctx, project)
	assert.NoError(t, err)
	assert.Equal(t, project, created)

	found, err := repo.GetByID(ctx, project.ProjectId)
	assert.NoError(t, err)
	assert.Equal(t, project, found)

	_, err = repo.GetByID(ctx, "project not found")
	assert.Error(t, err)
}

func TestInMemoryProject_List(t *testing.T) {
	repo := NewInMemoryProjectRepo()
	ctx := context.Background()

	project1 := &projectpb.Project{ProjectId: "u1"}
	project2 := &projectpb.Project{ProjectId: "u2"}

	repo.Create(ctx, project1)
	repo.Create(ctx, project2)

	projects, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, projects, 2)
}

func TestInMemoryProject_UpdateAndDelete(t *testing.T) {
	repo := NewInMemoryProjectRepo()
	ctx := context.Background()

	project := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issues",
	}

	created, err := repo.Create(ctx, project)
	assert.NoError(t, err)
	assert.Equal(t, project, created)

	result, err := repo.Update(ctx, project)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	fakeProject := &projectpb.Project{
		ProjectId:   "does-not-exist",
		Name:        "Ghost Project",
		Description: "This shouldn't exist",
	}

	_, err = repo.Update(ctx, fakeProject)
	assert.Error(t, err)
	assert.EqualError(t, err, "project not found")

	del, err := repo.Delete(ctx, project.ProjectId)
	assert.NoError(t, err)
	assert.NotNil(t, del)

	_, err = repo.Delete(ctx, "del error")
	assert.Error(t, err)
}
