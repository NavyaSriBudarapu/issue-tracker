package projectrepository

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"git.epam.com/go-language-global-mentoring-program/pkg/memdbschema"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"

	"github.com/hashicorp/go-memdb"
)

type MemDbProjectRepo struct {
	db *memdb.MemDB
	mu sync.RWMutex // 🔐 protects db access
}

func NewMemDbProjectRepo() *MemDbProjectRepo {
	dbSchema := &memdb.DBSchema{
		Tables: map[string]*memdb.TableSchema{
			"project": memdbschema.ProjectSchema,
		},
	}

	db, err := memdb.NewMemDB(dbSchema)
	if err != nil {
		panic(fmt.Sprintf("failed to create memdb: %v", err))
	}

	return &MemDbProjectRepo{db: db}
}

func (r *MemDbProjectRepo) Create(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	err := txn.Insert("project", p)
	if err != nil {
		return nil, err
	}
	txn.Commit()
	return p, nil
}

func (r *MemDbProjectRepo) GetByID(ctx context.Context, id string) (*projectpb.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	raw, err := txn.First("project", "id", id)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("project not found")
	}

	p, ok := raw.(*projectpb.Project)
	if !ok {
		return nil, errors.New("failed to get project")
	}
	return p, nil
}

func (r *MemDbProjectRepo) List(ctx context.Context) ([]*projectpb.Project, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	it, err := txn.Get("project", "id")
	if err != nil {
		return nil, err
	}

	var projects []*projectpb.Project
	for obj := it.Next(); obj != nil; obj = it.Next() {
		project, ok := obj.(*projectpb.Project)
		if !ok {
			return nil, errors.New("type assert to *projectpb.Project failed")
		}
		projects = append(projects, project)
	}
	return projects, nil
}

func (r *MemDbProjectRepo) Update(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("project", "id", p.ProjectId)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("project not found")
	}

	err = txn.Insert("project", p)
	if err != nil {
		return nil, err
	}
	txn.Commit()
	return p, nil
}

func (r *MemDbProjectRepo) Delete(ctx context.Context, id string) (*projectpb.Project, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("project", "id", id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("project not found")
	}

	project, ok := existing.(*projectpb.Project)
	if !ok {
		return nil, errors.New("type assert to *projectpb.Project failed")
	}

	err = txn.Delete("project", project)
	if err != nil {
		return nil, err
	}

	txn.Commit()
	return project, nil
}

// GetIssueIDsByProjectID retrieves all issue IDs linked to a specific project ID
func (r *MemDbProjectRepo) GetIssueIDsByProjectID(ctx context.Context, projectID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Start a transaction for reading the data
	txn := r.db.Txn(false)
	defer txn.Abort()

	// Fetch all records where project_id matches the given projectID
	it, err := txn.Get("issues", "project_id", projectID) // Assuming "issues" table exists and has an index on "project_id"
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issues: %w", err)
	}

	var issueIDs []string
	for obj := it.Next(); obj != nil; obj = it.Next() {
		issue, ok := obj.(*issuepb.Issue)
		if !ok {
			return nil, fmt.Errorf("type assertion failed for issue object")
		}
		issueIDs = append(issueIDs, issue.IssueId)
	}

	return issueIDs, nil
}
