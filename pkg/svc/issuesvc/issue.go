package issuesvc

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	issue "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	project "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	user "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
	"git.epam.com/go-language-global-mentoring-program/pkg/svc/issuesvc/validations"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type IssueServer struct {
	issue.UnimplementedIssueServiceServer
	// Server represents your gRPC service struct with DI
	IssueRepo     issuerepository.IssueRepository
	UserClient    user.UserServiceClient
	ProjectClient project.ProjectServiceClient
}

// ==== ISSUE METHODS ====
// CreateIssue creates an issue with certain constraints on status and assignee.

func (s *IssueServer) CreateIssue(ctx context.Context, req *issue.CreateIssueRequest) (*issue.CreateIssueResponse, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("CreateIssue - validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	// Check allowed statuses at creation time
	if err := validations.ValidateCreateStatus(req.GetStatus()); err != nil {
		return nil, err
	}

	// Check if project exists
	if err := validations.ValidateProjectExistence(ctx, s.ProjectClient, req.GetProjectId()); err != nil {
		return nil, err
	}

	// Validate assignee logic
	if err := validations.ValidateAssigneeStatusRules(req.GetStatus(), req.GetAssigneeId()); err != nil {
		return nil, err
	}

	// If status is ASSIGNED, verify assignee exists
	if req.GetStatus() == issue.IssueStatus_ASSIGNED {
		if err := validations.ValidateAssigneeExistence(ctx, s.UserClient, req.GetAssigneeId()); err != nil {
			return nil, err
		}
	}

	// Generate new Issue ID and timestamps
	id := uuid.NewString()
	now := timestamppb.Now()

	newIssue := &issue.Issue{
		IssueId:     id,
		CreateDate:  now,
		ModifyDate:  now,
		Summary:     req.GetSummary(),
		Description: req.GetDescription(),
		Status:      req.GetStatus(),
		Type:        req.GetType(),
		Priority:    req.GetPriority(),
		ProjectId:   req.GetProjectId(),
		AssigneeId:  req.GetAssigneeId(),
	}

	created, err := s.IssueRepo.Create(ctx, newIssue)
	// Save to the map
	if err != nil {
		loggers.Logger.Error("Failed to save issue", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to save issue: %v", err)
	}

	loggers.Logger.Info("Issue created successfully",
		zap.String("issue_id", id),
		zap.String("project_id", req.GetProjectId()),
		zap.String("status", req.GetStatus().String()),
	)

	return &issue.CreateIssueResponse{Issue: created}, nil
}

// Update issue
func (s *IssueServer) UpdateIssue(ctx context.Context, req *issue.UpdateIssueRequest) (*issue.Issue, error) {
	updated := req.GetIssue()
	if updated == nil {
		loggers.Logger.Warn("UpdateIssue - request missing issue data")
		return nil, status.Error(codes.InvalidArgument, "issue data must be provided")
	}

	existing, err := s.IssueRepo.GetByID(ctx, updated.IssueId)
	if err != nil {
		loggers.Logger.Warn("UpdateIssue - issue not found", zap.String("issue_id", updated.IssueId))
		return nil, status.Error(codes.NotFound, "issue not found")
	}

	// Use the combined validation helper to check all update rules at once
	if err := validations.ValidateUpdateIssue(updated, existing); err != nil {
		return nil, err
	}

	// Update timestamps
	updated.CreateDate = existing.CreateDate
	updated.ModifyDate = timestamppb.Now()

	updatedissue , err := s.IssueRepo.Update(ctx, updated)
	if err != nil {
		loggers.Logger.Error("UpdateIssue - failed to update", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to update issue: %v", err)
	}

	loggers.Logger.Info("Issue updated successfully", zap.String("issue_id", updated.IssueId))
	return updatedissue, nil
}

func (s *IssueServer) GetIssue(ctx context.Context, req *issue.GetIssueRequest) (*issue.GetIssueResponse, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("GetIssue - validations failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed : %v", err)
	}

	// using issuerepo to fetch the isse
	iss, err := s.IssueRepo.GetByID(ctx, req.IssueId)
	if err != nil {
		loggers.Logger.Warn("GetIssue - issue not found", zap.String("issue_id", req.IssueId))
		return nil, status.Error(codes.NotFound, "issue not found")
	}

	loggers.Logger.Info("Issue retrieved successfully", zap.String("issue_id", req.IssueId))
	return &issue.GetIssueResponse{Issue: iss}, nil
}

func (s *IssueServer) ListIssues(ctx context.Context, req *issue.ListIssuesRequest) (*issue.ListIssuesResponse, error) {
	list, err := s.IssueRepo.List(ctx)
	if err != nil {
		loggers.Logger.Error("ListIssue failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "could not list issues")
	}
	loggers.Logger.Info("ListIssues - issues listed", zap.Int("total_issues", len(list)))
	return &issue.ListIssuesResponse{Issues: list}, nil
}

func (s *IssueServer) DeleteIssue(ctx context.Context, req *issue.DeleteIssueRequest) (*issue.Issue, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("DeleteIssue - validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	iss, err := s.IssueRepo.Delete(ctx, req.GetIssueId())
	if err != nil {
		loggers.Logger.Warn("DeleteIssue - issue not found", zap.String("issue_id", req.IssueId))
		return nil, status.Error(codes.NotFound, "issue not found")
	}

	loggers.Logger.Info("Issue deleted", zap.String("issue_id", req.IssueId))
	return iss, nil
}
