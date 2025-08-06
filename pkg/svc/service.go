package svc

import (

	// Import individual entity modules

	project "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	user "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/projectrepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/repositoryuser"
)

type Server struct {
	UserClient    user.UserServiceClient
	ProjectClient project.ProjectServiceClient

	UserRepo    repositoryuser.UserRepository
	ProjectRepo projectrepository.ProjectRepository
	IssueRepo   issuerepository.IssueRepository
}

