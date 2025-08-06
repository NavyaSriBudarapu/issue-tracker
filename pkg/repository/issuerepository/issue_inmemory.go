package issuerepository

import (
	"context"
	"errors"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
)

type InMemoryIssueRepo struct {
	data map[string]*issue.Issue
}

// constructor
func NewInMemoryIssueRepo() *InMemoryIssueRepo {
	return &InMemoryIssueRepo{
		data: make(map[string]*issue.Issue),
	}
}

func (r *InMemoryIssueRepo) Create(ctx context.Context, iss *issue.Issue) (*issue.Issue, error) {
	r.data[iss.IssueId] = iss
	return iss, nil
}

func (r *InMemoryIssueRepo) GetByID(ctx context.Context, id string) (*issue.Issue, error) {
	iss, ok := r.data[id]
	if !ok {
		return nil, errors.New("issue not found")
	}
	return iss, nil
}

func (r *InMemoryIssueRepo) List(ctx context.Context) ([]*issue.Issue, error) {
	issues := make([]*issue.Issue, 0, len(r.data))
	for _, iss := range r.data {
		issues = append(issues, iss)
	}
	return issues, nil
}

func (r *InMemoryIssueRepo) Update(ctx context.Context, iss *issue.Issue) (*issue.Issue, error) {
	if _, ok := r.data[iss.IssueId]; !ok {
		return nil, errors.New("issue not found")
	}
	r.data[iss.IssueId] = iss
	return iss, nil
}

func (r *InMemoryIssueRepo) Delete(ctx context.Context, id string) (*issue.Issue, error) {
	iss, ok := r.data[id]
	if !ok {
		return nil, errors.New("issue not found")
	}
	delete(r.data, id)
	return iss, nil
}
