package projectsvc

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/projectrepository"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProjectServer struct {
	project.UnimplementedProjectServiceServer
	// Server represents your gRPC service struct with DI
	ProjectRepo projectrepository.ProjectRepository
}

// === PROJECT METHODS ===

func (s *ProjectServer) CreateProject(ctx context.Context, req *project.CreateProjectRequest) (*project.CreateProjectResponse, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("CreateProject Validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	p := &project.Project{
		ProjectId:   uuid.NewString(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
	}

	created, err := s.ProjectRepo.Create(ctx, p)
	if err != nil {
		loggers.Logger.Error("CreateProject failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to create a project")
	}

	loggers.Logger.Info("Project Created", zap.String("project_id", created.ProjectId))
	return &project.CreateProjectResponse{Project: created}, nil
}

func (s *ProjectServer) GetProject(ctx context.Context, req *project.GetProjectRequest) (*project.GetProjectResponse, error) {
	p, err := s.ProjectRepo.GetByID(ctx, req.GetProjectId())
	if err != nil {
		loggers.Logger.Warn("GetProject failed", zap.Error(err))
		return nil, status.Error(codes.NotFound, err.Error())
	}
	loggers.Logger.Info("GetProject Success")
	return &project.GetProjectResponse{Project: p}, nil
}

func (s *ProjectServer) ListProjects(ctx context.Context, _ *project.ListProjectsRequest) (*project.ListProjectsResponse, error) {
	projects, err := s.ProjectRepo.List(ctx)
	if err != nil {
		loggers.Logger.Error("ListProjects failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "could not list projects")
	}
	loggers.Logger.Info("ListProject success", zap.Int("total_projects", len(projects)))
	return &project.ListProjectsResponse{Projects: projects}, nil
}

func (s *ProjectServer) UpdateProject(ctx context.Context, req *project.UpdateProjectRequest) (*project.Project, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("UpdateProject validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}
	p := req.GetProject()
	if p == nil || p.ProjectId == "" || p.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "project ID and name are required")
	}

	updated, err := s.ProjectRepo.Update(ctx, p)
	if err != nil {
		loggers.Logger.Warn("UpdatedProject failed", zap.Error(err))
		return nil, status.Error(codes.NotFound, err.Error())
	}
	loggers.Logger.Info("Project updated", zap.String("project_id", updated.ProjectId))
	return updated, nil
}

func (s *ProjectServer) DeleteProject(ctx context.Context, req *project.DeleteProjectRequest) (*project.Project, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("DeleteProject validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}
	deleted, err := s.ProjectRepo.Delete(ctx, req.GetProjectId())
	if err != nil {
		loggers.Logger.Warn("DeleteProject failed", zap.Error(err))
		return nil, status.Error(codes.NotFound, err.Error())
	}
	loggers.Logger.Info("Project deleted", zap.String("project_id", deleted.ProjectId))
	return deleted, nil
}
