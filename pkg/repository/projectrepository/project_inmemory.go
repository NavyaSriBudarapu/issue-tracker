package projectrepository

import (
	"context"
	"errors"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
)

type InMemoryProjectRepo struct {
	data map[string]*projectpb.Project //*projectpb.Project is a struct form the project.pb.go file
}

// constructor
func NewInMemoryProjectRepo() *InMemoryProjectRepo {
	projectRepo := &InMemoryProjectRepo{
		data: make(map[string]*projectpb.Project),
	}
	return projectRepo
}

func (r *InMemoryProjectRepo) Create(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	r.data[p.ProjectId] = p // r.data is map and p.projectID is the key and = p mean that we are putting p in that p.projectID key
	return p, nil
}

func (r *InMemoryProjectRepo) GetByID(ctx context.Context, id string) (*projectpb.Project, error) {
	p, ok := r.data[id]
	if !ok {
		return nil, errors.New("project not found")
	}
	return p, nil
}

func (r *InMemoryProjectRepo) List(ctx context.Context) ([]*projectpb.Project, error) {
	// Create a slice of Project pointers.
	// Loop through the map(data) and collect all projects.
	projects := make([]*projectpb.Project, 0, len(r.data))
	for _, p := range r.data {
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *InMemoryProjectRepo) Update(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	// Check if the project already exists.
	// If not, return an error.
	_, ok := r.data[p.ProjectId]
	if !ok {
		return nil, errors.New("project not found")
	}
	r.data[p.ProjectId] = p //updating
	return p, nil
}

func (r *InMemoryProjectRepo) Delete(ctx context.Context, id string) (*projectpb.Project, error) {
	p, ok := r.data[id]
	if !ok {
		return nil, errors.New("project not found")
	}
	delete(r.data, id) //delete id from the map r.data
	return p, nil
}
