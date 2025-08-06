package fakedata

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/svc"
)

// InitFakeData seeds users, projects, and issues
func InitFakeData(srv *svc.Server) {
	SeedFakeUsers(srv.UserRepo)
	SeedFakeProjects(srv.ProjectRepo)

	users, _ := srv.UserRepo.List(context.Background())
	projects, _ := srv.ProjectRepo.List(context.Background())

	userIDs := make([]string, len(users))
	for i, u := range users {
		userIDs[i] = u.UserId
	}

	projectIDs := make([]string, len(projects))
	for i, p := range projects {
		projectIDs[i] = p.ProjectId
	}

	SeedFakeIssues(srv.IssueRepo, projectIDs, userIDs)
}
