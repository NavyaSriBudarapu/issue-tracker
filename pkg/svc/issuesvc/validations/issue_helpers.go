package validations

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	issue "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	project "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	user "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"go.uber.org/zap"
)

// ValidateProjectExistence checks if the project exists via ProjectClient.
func ValidateProjectExistence(ctx context.Context, projectClient project.ProjectServiceClient, projectID string) error {
	_, err := projectClient.GetProject(ctx, &project.GetProjectRequest{ProjectId: projectID})
	if err != nil {
		loggers.Logger.Warn("Project not found", zap.String("project_id", projectID), zap.Error(err))
		return status.Errorf(codes.NotFound, "project with ID %s not found", projectID)
	}
	return nil
}

// ValidateAssigneeExistence checks if the assignee exists via UserClient.
func ValidateAssigneeExistence(ctx context.Context, userClient user.UserServiceClient, assigneeID string) error {
	// check if assigneeID is a valid uuid format
	if _, err := uuid.Parse(assigneeID); err != nil {
		loggers.Logger.Warn("Invalid assigne_id format", zap.String("assignee_id", assigneeID), zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "assigne_id must be a valid: %v", err)
	}

	// check if use exists via grpc call
	_, err := userClient.GetUser(ctx, &user.GetUserRequest{
		Identifier: &user.GetUserRequest_UserId{UserId: assigneeID},
	})
	if err != nil {
		switch status.Code(err) {
		case codes.NotFound:
			loggers.Logger.Warn("Assignee not found", zap.String("assignee_id", assigneeID), zap.Error(err))
			return status.Errorf(codes.NotFound, "assignee with ID %s not found", assigneeID)
		default:
			loggers.Logger.Error("Error checking assignee existence", zap.String("assignee_id", assigneeID), zap.Error(err))
			return status.Errorf(codes.Internal, "internal error while checking assignee existence: %v", err)
		}
	}
	return nil
}

// ValidateAssigneeStatusRules validates assignee presence according to the issue status.
func ValidateAssigneeStatusRules(issueStatus issue.IssueStatus, assigneeID string) error {
	if issueStatus == issue.IssueStatus_ASSIGNED {
		if assigneeID == "" {
			return status.Errorf(codes.InvalidArgument, "assignee_id is required when status is ASSIGNED")
		}
	} else if issueStatus == issue.IssueStatus_NEW && assigneeID != "" {
		loggers.Logger.Warn("assignee_id should not be set for NEW status")
		return status.Errorf(codes.InvalidArgument, "assignee_id must be empty when status is NEW")
	}
	return nil
}

// ValidateCreatingNewIsssue
func ValidateCreateStatus(issueStatus issue.IssueStatus) error {
	if issueStatus != issue.IssueStatus_NEW && issueStatus != issue.IssueStatus_ASSIGNED {
		return status.Errorf(codes.InvalidArgument, "issue can only be created with status NEW or ASSIGNED")
	}
	return nil
}
