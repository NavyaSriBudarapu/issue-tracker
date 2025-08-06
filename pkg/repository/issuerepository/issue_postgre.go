package issuerepository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/timestamppb"

	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/dbinterface"
	"gorm.io/gorm"
)

type PgIssueRepo struct {
	db dbinterface.DBExecutor
}

func NewPgIssueRepo(db dbinterface.DBExecutor) *PgIssueRepo {
	return &PgIssueRepo{db: db}
}

func (r *PgIssueRepo) Create(ctx context.Context, iss *issuepb.Issue) (*issuepb.Issue, error) {
	//map protobuf issue to gorm model issue
	issueModel := models.Issue{
		IssueID:     iss.IssueId,
		Summary:     iss.Summary,
		Description: iss.Description,
		Status:      issuepb.IssueStatus_name[int32(iss.Status)],
		Resolution:  issuepb.IssueResolution_name[int32(iss.Resolution)],
		Type:        issuepb.IssueType_name[int32(iss.Type)],
		Priority:    issuepb.IssuePriority_name[int32(iss.Priority)],
		ProjectID: iss.ProjectId,
	}

	// Handle nullable AssigneeID
	if iss.AssigneeId == "" { // If empty or unset
		issueModel.AssigneeID = nil
	} else {
		issueModel.AssigneeID = &iss.AssigneeId
	}

	//save the issue into the db
	result := r.db.WithContext(ctx).Create(&issueModel)
	if result.Error != nil {
		return nil, result.Error
	}

	//if the issueid was empty, it will now be populated with the auto-generated value
	iss.IssueId = issueModel.IssueID

	//return created issue
	return iss, nil
}

func (r *PgIssueRepo) GetByID(ctx context.Context, id string) (*issuepb.Issue, error) {
	var issueModel models.Issue

	result := r.db.WithContext(ctx).First(&issueModel, "issue_id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("issue not found")
		}
		return nil, result.Error
	}
	var assigneeID string
	if issueModel.AssigneeID != nil {
		assigneeID = *issueModel.AssigneeID
	}

	issue := &issuepb.Issue{
		IssueId:     issueModel.IssueID,
		CreateDate:  timestamppb.New(issueModel.CreateDate),
		ModifyDate:  timestamppb.New(issueModel.ModifyDate),
		Summary:     issueModel.Summary,
		Description: issueModel.Description,
		// 	Take the string "ASSIGNED" from the DB
		// → turn it into 2 using the value map
		// → cast it into the proper Go enum type
		Status:     issuepb.IssueStatus(issuepb.IssueStatus_value[issueModel.Status]),
		Resolution: issuepb.IssueResolution(issuepb.IssueResolution_value[issueModel.Resolution]),
		Type:       issuepb.IssueType(issuepb.IssueType_value[issueModel.Type]),
		Priority:   issuepb.IssuePriority(issuepb.IssuePriority_value[issueModel.Priority]),
		ProjectId:  issueModel.ProjectID,
		AssigneeId: assigneeID, // now safe even if nil
	}

	// Return the mapped Protobuf Issue object
	return issue, nil
}

func (r *PgIssueRepo) List(ctx context.Context) ([]*issuepb.Issue, error) {
	var issueModels []models.Issue

	result := r.db.WithContext(ctx).Find(&issueModels)
	if result.Error != nil {
		return nil, result.Error
	}

	issues := make([]*issuepb.Issue, 0, len(issueModels))
	for _, issueModel := range issueModels {
		var assigneeId string
		if issueModel.AssigneeID != nil {
			assigneeId = *issueModel.AssigneeID
		} else {
			assigneeId = "" // no assignee
		}

		issues = append(issues, &issuepb.Issue{
			IssueId:     issueModel.IssueID,
			CreateDate:  timestamppb.New(issueModel.CreateDate),
			ModifyDate:  timestamppb.New(issueModel.ModifyDate),
			Summary:     issueModel.Summary,
			Description: issueModel.Description,
			Status:      issuepb.IssueStatus(issuepb.IssueStatus_value[issueModel.Status]),
			Resolution:  issuepb.IssueResolution(issuepb.IssueResolution_value[issueModel.Resolution]),
			Type:        issuepb.IssueType(issuepb.IssueType_value[issueModel.Type]),
			Priority:    issuepb.IssuePriority(issuepb.IssuePriority_value[issueModel.Priority]),
			
			ProjectId:  issueModel.ProjectID,
			AssigneeId: assigneeId,
		})
	}

	return issues, nil
}

func (r *PgIssueRepo) Update(ctx context.Context, iss *issuepb.Issue) (*issuepb.Issue, error) {
	var issueModel models.Issue

	// Check if the issue exists in the database by `IssueID`
	result := r.db.WithContext(ctx).First(&issueModel, "issue_id = ?", iss.IssueId)
	if result.Error != nil {
		// If the issue isn't found, return an error
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("issue not found")
		}
		return nil, result.Error // Handle any other errors
	}

	// Update fields in the GORM model from the incoming Protobuf issue object
	issueModel.Summary = iss.Summary
	issueModel.Description = iss.Description
	issueModel.Status = issuepb.IssueStatus_name[int32(issuepb.IssueStatus_ASSIGNED)]
	issueModel.Resolution = issuepb.IssueResolution_name[int32(issuepb.IssueResolution_FIXED)]
	issueModel.Type = issuepb.IssueType_name[int32(issuepb.IssueType_BUG)]
	issueModel.Priority = issuepb.IssuePriority_name[int32(issuepb.IssuePriority_CRITICAL)]

	// issueModel.Status = int16(iss.Status) // Convert from Protobuf Enum Type to int16
	// issueModel.Resolution = int16(iss.Resolution)
	// issueModel.Type = int16(iss.Type)
	// issueModel.Priority = int16(iss.Priority)
	issueModel.ProjectID = iss.ProjectId
	if iss.AssigneeId == "" {
		issueModel.AssigneeID = nil // Handle nullable field for `AssigneeID`
	} else {
		issueModel.AssigneeID = &iss.AssigneeId
	}

	// Save changes to the database
	saveResult := r.db.WithContext(ctx).Save(&issueModel)
	if saveResult.Error != nil {
		return nil, saveResult.Error
	}

	// Map the updated GORM model back to a Protobuf issue object
	updatedIssue := &issuepb.Issue{
		IssueId:     issueModel.IssueID,
		CreateDate:  timestamppb.New(issueModel.CreateDate),
		ModifyDate:  timestamppb.New(issueModel.ModifyDate),
		Summary:     issueModel.Summary,
		Description: issueModel.Description,

		Status:      issuepb.IssueStatus(issuepb.IssueStatus_value[issueModel.Status]),
		Resolution:  issuepb.IssueResolution(issuepb.IssueResolution_value[issueModel.Resolution]),
		Type:        issuepb.IssueType(issuepb.IssueType_value[issueModel.Type]),
		Priority:    issuepb.IssuePriority(issuepb.IssuePriority_value[issueModel.Priority]),

		ProjectId:  issueModel.ProjectID,
		AssigneeId: *issueModel.AssigneeID, // Handles `nil` if no AssigneeID exists
	}

	// Return the updated issue object
	return updatedIssue, nil

}

func (r *PgIssueRepo) Delete(ctx context.Context, id string) (*issuepb.Issue, error) {
	// Define a variable to store the existing GORM model
	var issueModel models.Issue

	// Check if the issue exists in the database by `IssueID`
	result := r.db.WithContext(ctx).First(&issueModel, "issue_id = ?", id)
	if result.Error != nil {
		// If the issue doesn't exist, return an error
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("issue not found")
		}
		return nil, result.Error // Handle any other DB errors
	}

	// Delete the issue from the database
	delResult := r.db.WithContext(ctx).Delete(&issueModel)
	if delResult.Error != nil {
		return nil, delResult.Error // Return any errors that occur during deletion
	}

	// Map the deleted GORM model back to a Protobuf issue object for confirmation
	deletedIssue := &issuepb.Issue{
		IssueId:     issueModel.IssueID,
		Summary:     issueModel.Summary,
		Description: issueModel.Description,
		Status:      issuepb.IssueStatus(issuepb.IssueStatus_value[issueModel.Status]),
		Resolution:  issuepb.IssueResolution(issuepb.IssueResolution_value[issueModel.Resolution]),
		Type:        issuepb.IssueType(issuepb.IssueType_value[issueModel.Type]),
		Priority:    issuepb.IssuePriority(issuepb.IssuePriority_value[issueModel.Priority]),
		ProjectId:  issueModel.ProjectID,
		AssigneeId: *issueModel.AssigneeID, // Can be `nil` if unassigned
	}

	// Return the deleted issue details
	return deletedIssue, nil
}

func (r *PgIssueRepo) GetIssueIDsByAssigneeID(ctx context.Context, assigneeID string) ([]string, error) {
	var issueIDs []string

	err := r.db.WithContext(ctx).
		Model(&models.Issue{}).               // This tells GORM to query the issues table
		Where("assignee_id = ?", assigneeID). // Find issues where the assignee_id matches
		Pluck("issue_id", &issueIDs).         // Only select the issue_id column
		Error                                 // Retrieve any error that occurs
	// 	SELECT issue_id FROM issues WHERE assignee_id = 'the-user-uuid';

	if err != nil {
		return nil, err
	}

	return issueIDs, nil
}
