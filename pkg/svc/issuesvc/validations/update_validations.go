package validations

import (
	"git.epam.com/go-language-global-mentoring-program/loggers"
	issue "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ValidateMandatoryFields(updated *issue.Issue) error {
	if updated.Summary == "" || updated.Description == "" || updated.ProjectId == "" ||
		updated.Type == issue.IssueType_TYPE_UNSPECIFIED ||
		updated.Priority == issue.IssuePriority_PRIORITY_UNSPECIFIED {
		return status.Error(codes.InvalidArgument, "all fields except assigne, resolution and dates are mandatory")
	}
	return nil
}

func ValidateUpdateResolutionRules(updated, existing *issue.Issue) error{
	// if the updated status is resolved or closed, then a resolution must be there
	if (updated.Status == issue.IssueStatus_CLOSED || updated.Status == issue.IssueStatus_RESOLVED) &&
	updated.Resolution == issue.IssueResolution_RESOLUTION_UNSPECIFIED {
		return status.Error(codes.InvalidArgument, "resolution must be provided when status is resolved or closed")
	}
	
	// resolution is only allowed when the issue is in resolved or closed state
	if (updated.Status != issue.IssueStatus_CLOSED && updated.Status != issue.IssueStatus_RESOLVED) &&
	updated.Resolution != issue.IssueResolution_RESOLUTION_UNSPECIFIED{
		return status.Error(codes.InvalidArgument, "resolution is only allowed when the issue is RESOLVED or CLOSED")
	}

	// if the exisiting issue was already RESOLVED or CLOSED, we want to lock it down from further modification
	if existing.Status == issue.IssueStatus_RESOLVED || existing.Status == issue.IssueStatus_CLOSED{
		if updated.Status != existing.Status && updated.Status != issue.IssueStatus_REOPENED{
			return status.Error(codes.InvalidArgument, "can only transition from RESOLVED/CLOSED to REOPENED")
		}
		if updated.Status == existing.Status && updated.Resolution != existing.Resolution{
			return status.Error(codes.InvalidArgument, "resolution cannot be changed without opening the issue")
		}
	}
	return nil
}


func ValidateUpdatePayload(updated *issue.Issue) error {
	if err := updated.Validate(); err != nil {
		loggers.Logger.Warn("UpdateIssue - validation failed", zap.Error(err))
		return status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}
	return nil
}

func ValidateUpdateAssigneeRules(updated *issue.Issue) error {
	if updated.AssigneeId != "" && updated.Status == issue.IssueStatus_NEW {
		return status.Error(codes.InvalidArgument, "status must be ASSIGNED or beyond when assignee_id is provided")
	}
	if updated.Status >= issue.IssueStatus_ASSIGNED && updated.AssigneeId == "" {
		return status.Error(codes.InvalidArgument, "assignee_id is required for ASSIGNED or later statuses")
	}
	return nil
}

func ValidateStatusTransition(current, next issue.IssueStatus) error {
	allowedTransitions := map[issue.IssueStatus][]issue.IssueStatus{
		issue.IssueStatus_NEW:        {issue.IssueStatus_ASSIGNED},
		issue.IssueStatus_ASSIGNED:   {issue.IssueStatus_IN_PROGRESS},
		issue.IssueStatus_IN_PROGRESS:{issue.IssueStatus_RESOLVED, issue.IssueStatus_CLOSED},
		issue.IssueStatus_RESOLVED:   {issue.IssueStatus_REOPENED},
		issue.IssueStatus_CLOSED:     {issue.IssueStatus_REOPENED},
		issue.IssueStatus_REOPENED:   {issue.IssueStatus_ASSIGNED},
	}

	validNextStatuses := allowedTransitions[current]

	for _, valid := range validNextStatuses {
		if next == valid {
			return nil
		}
	}

	return status.Errorf(codes.InvalidArgument,
		"invalid status transition from %s to %s", current.String(), next.String())
}


// ValidateUpdateIssue is a helper that groups all update validations.
func ValidateUpdateIssue(updated, existing *issue.Issue) error {
	if err := ValidateUpdatePayload(updated); err != nil {
		return err
	}
	if err := ValidateUpdateAssigneeRules(updated); err != nil {
		return err
	}
	if err := ValidateUpdateResolutionRules(updated, existing); err != nil {
		return err
	}
	if err := ValidateStatusTransition(existing.Status, updated.Status); err != nil {
		return err
	}
	if err := ValidateMandatoryFields(updated); err != nil {
		return err
	}
	return nil
}
