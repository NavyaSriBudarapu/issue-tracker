package internal

import (
	"fmt"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/projectrepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/repositoryuser"
	"git.epam.com/go-language-global-mentoring-program/pkg/svc"
	"git.epam.com/go-language-global-mentoring-program/pkg/svc/issuesvc"
	"git.epam.com/go-language-global-mentoring-program/pkg/svc/projectsvc"
	"git.epam.com/go-language-global-mentoring-program/pkg/svc/usersvc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewGRPCServer creates a new gRPC server and registers services.
func NewGRPCServer(userClient user.UserServiceClient, projectClient project.ProjectServiceClient, issueClient issue.IssueServiceClient,
	userRepo repositoryuser.UserRepository,
	projectRepo projectrepository.ProjectRepository,
	issueRepo issuerepository.IssueRepository) (*grpc.Server, *svc.Server, error) {
	// Create Server instance
	srv := &svc.Server{
		UserClient:    userClient,
		ProjectClient: projectClient,

		UserRepo:    userRepo,
		ProjectRepo: projectRepo,
		IssueRepo:   issueRepo,
	}

	grpcServer := grpc.NewServer()
	if grpcServer == nil {
		return nil, nil, fmt.Errorf("failed to create grpc server")
	}

	userServer := &usersvc.UserServer{UserRepo: srv.UserRepo}
	projectServer := &projectsvc.ProjectServer{ProjectRepo: srv.ProjectRepo}
	issueServer := &issuesvc.IssueServer{
		IssueRepo:     srv.IssueRepo,
		UserClient:    srv.UserClient,
		ProjectClient: srv.ProjectClient,
	}

	user.RegisterUserServiceServer(grpcServer, userServer)
	project.RegisterProjectServiceServer(grpcServer, projectServer)
	issue.RegisterIssueServiceServer(grpcServer, issueServer)
	reflection.Register(grpcServer)

	return grpcServer, srv, nil
}
