package issuerepository

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"git.epam.com/go-language-global-mentoring-program/pkg/memdbschema"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"

	"github.com/hashicorp/go-memdb"
)

type MemDbIssueRepo struct {
	db *memdb.MemDB
	mu sync.RWMutex // 🔐 protects db access
}

func NewMemDbIssueRepo() *MemDbIssueRepo {
	dbSchema := &memdb.DBSchema{
		Tables: map[string]*memdb.TableSchema{
			"issue": memdbschema.IssueSchema,
		},
	}

	db, err := memdb.NewMemDB(dbSchema)
	if err != nil {
		panic(fmt.Sprintf("failed to create memdb: %v", err))
	}

	return &MemDbIssueRepo{db: db}
}

func (r *MemDbIssueRepo) Create(ctx context.Context, i *issuepb.Issue) (*issuepb.Issue, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	err := txn.Insert("issue", i)
	if err != nil {
		return nil, err
	}

	txn.Commit()
	return i, nil
}

func (r *MemDbIssueRepo) GetByID(ctx context.Context, id string) (*issuepb.Issue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	raw, err := txn.First("issue", "id", id)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("issue not found")
	}

	i, ok := raw.(*issuepb.Issue)
	if !ok {
		return nil, errors.New("type assertion failed")
	}
	return i, nil
}

func (r *MemDbIssueRepo) List(ctx context.Context) ([]*issuepb.Issue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn := r.db.Txn(false)
	defer txn.Abort()

	it, err := txn.Get("issue", "id")
	if err != nil {
		return nil, err
	}

	var issues []*issuepb.Issue
	for obj := it.Next(); obj != nil; obj = it.Next() {
		iss, ok := obj.(*issuepb.Issue)
		if !ok {
			return nil, errors.New("type assertion failed")
		}
		issues = append(issues, iss)
	}

	return issues, nil
}

func (r *MemDbIssueRepo) Update(ctx context.Context, i *issuepb.Issue) (*issuepb.Issue, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("issue", "id", i.IssueId)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("cannot find issue")
	}

	err = txn.Insert("issue", i)
	if err != nil {
		return nil, err
	}

	txn.Commit()
	return i, nil
}

func (r *MemDbIssueRepo) Delete(ctx context.Context, id string) (*issuepb.Issue, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn := r.db.Txn(true)
	defer txn.Abort()

	existing, err := txn.First("issue", "id", id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("cannot find issue")
	}

	iss, ok := existing.(*issuepb.Issue)
	if !ok {
		return nil, errors.New("type assertion failed")
	}

	err = txn.Delete("issue", iss)
	if err != nil {
		return nil, err
	}

	txn.Commit()
	return iss, nil
}

func (r *MemDbIssueRepo) GetIssueIDsByAssigneeID(ctx context.Context, assigneeID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Start a read-only transaction
	txn := r.db.Txn(false)
	defer txn.Abort()

	// Query the "issues" table with the "assignee_id" index
	it, err := txn.Get("issue", "assignee_id", assigneeID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issues by assignee_id %s: %w", assigneeID, err)
	}

	// Collect all matching issue IDs
	var issueIDs []string
	for obj := it.Next(); obj != nil; obj = it.Next() {
		issue, ok := obj.(*issuepb.Issue)
		if !ok {
			return nil, fmt.Errorf("type assertion failed when retrieving issue")
		}
		issueIDs = append(issueIDs, issue.IssueId)
	}

	return issueIDs, nil
}
