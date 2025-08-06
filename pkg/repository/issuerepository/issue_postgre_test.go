package issuerepository

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/dbmocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

func TestPgIssueRepo_Create(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		issue       *issuepb.Issue
		setupmocks  func(*dbmocks.MockDBExecutor)
		wantErr     bool
		wantIssueId string
	}{
		{
			name: "issue create success with existing ID",
			issue: &issuepb.Issue{
				IssueId:    "i123",
				ProjectId:  "p123",
				AssigneeId: "u123",
			},
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Issue")).Return(&gorm.DB{Error: nil})
			},
			wantErr:     false,
			wantIssueId: "i123",
		},
		{
			name: "issue create success with DB-generated ID",
			issue: &issuepb.Issue{
				IssueId:    "",
				ProjectId:  "p456",
				AssigneeId: "u456",
			},
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Issue")).
					Run(func(args mock.Arguments) {
						arg := args.Get(0).(*models.Issue)
						arg.IssueID = "generated789"
					}).
					Return(&gorm.DB{Error: nil})
			},
			wantErr:     false,
			wantIssueId: "generated789",
		},
		{
			name: "issue create failure from DB",
			issue: &issuepb.Issue{
				IssueId:    "i789",
				ProjectId:  "p789",
				AssigneeId: "u789",
			},
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Issue")).
					Return(&gorm.DB{Error: errors.New("failed to create issue")})
			},
			wantErr: true,
		},
		{
			name: "create issue with empty assignee ID",
			issue: &issuepb.Issue{
				IssueId:    "i999",
				ProjectId:  "p999",
				AssigneeId: "", // <-- triggers the nil path
			},
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Issue")).
					Run(func(args mock.Arguments) {
						arg := args.Get(0).(*models.Issue)
						// Assert AssigneeID is nil inside mock
						assert.Nil(t, arg.AssigneeID)
					}).
					Return(&gorm.DB{Error: nil})
			},
			wantErr:     false,
			wantIssueId: "i999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(dbmocks.MockDBExecutor)
			repo := NewPgIssueRepo(mockRepo)
			tt.setupmocks(mockRepo)

			res, err := repo.Create(ctx, tt.issue)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.wantIssueId, res.IssueId)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPgIssueRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	id := "i123"
	issueObj := &models.Issue{
		IssueID:   "i123",
		ProjectID: "p123",
	}
	tests := []struct {
		name       string
		issueID    string
		setupmocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name:    "get issue success",
			issueID: id,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Issue"), "issue_id = ?", id).Run(func(args mock.Arguments) {
					i := args.Get(0).(*models.Issue)
					*i = *issueObj
				}).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name:    "get issue failed",
			issueID: id,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Issue"), "issue_id = ?", id).Run(func(args mock.Arguments) {
					i := args.Get(0).(*models.Issue)
					*i = *issueObj
				}).Return(&gorm.DB{Error: errors.New("failed")})
			},
			wantErr: true,
		},
		{name: "get issue nil",
			issueID: id,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Issue"), "issue_id = ?", id).Run(func(args mock.Arguments) {
					i := args.Get(0).(*models.Issue)
					*i = *issueObj
				}).Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(dbmocks.MockDBExecutor)
			repo := NewPgIssueRepo(mockRepo)
			tt.setupmocks(mockRepo)
			res, err := repo.GetByID(ctx, tt.issueID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.issueID, res.IssueId)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPgIssueRepo_List(t *testing.T) {
	ctx := context.Background()

	now := time.Now()
	assigneeID := "u123"

	issueList := &[]models.Issue{
		{
			IssueID:     "i123",
			CreateDate:  now,
			ModifyDate:  now,
			Summary:     "Fix bug",
			Description: "Fix login issue",
			Status:      issuepb.IssueStatus_name[int32(issuepb.IssueStatus_ASSIGNED)],
			Resolution:  issuepb.IssueResolution_name[int32(issuepb.IssueResolution_FIXED)],
			Type:        issuepb.IssueType_name[int32(issuepb.IssueType_BUG)],
			Priority:    issuepb.IssuePriority_name[int32(issuepb.IssuePriority_CRITICAL)],
			ProjectID:  "p123",
			AssigneeID: &assigneeID,
		},
	}

	tests := []struct {
		name       string
		setupMocks func(*dbmocks.MockDBExecutor)
		wantList   []*issuepb.Issue
		wantErr    bool
	}{
		{
			name: "list issues success",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("Find", mock.Anything).Run(func(args mock.Arguments) {
					ptr := args.Get(0).(*[]models.Issue)
					*ptr = *issueList
				}).Return(&gorm.DB{Error: nil})
			},
			wantList: []*issuepb.Issue{
				{
					IssueId:     "i123",
					CreateDate:  timestamppb.New(now),
					ModifyDate:  timestamppb.New(now),
					Summary:     "Fix bug",
					Description: "Fix login issue",
					Status:      issuepb.IssueStatus_ASSIGNED,
					Resolution:  issuepb.IssueResolution_FIXED,
					Type:        issuepb.IssueType_BUG,
					Priority:    issuepb.IssuePriority_CRITICAL,
					ProjectId:   "p123",
					AssigneeId:  "u123",
				},
			},
			wantErr: false,
		},
		{
			name: "list issues db failure",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("Find", mock.Anything).Return(&gorm.DB{
					Error: errors.New("db failed"),
				})
			},
			wantList: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgIssueRepo(mockDB)

			tt.setupMocks(mockDB)

			gotList, err := repo.List(ctx)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, gotList)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantList, gotList)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgIssueRepo_Update(t *testing.T) {
	ctx := context.Background()

	// Input protobuf
	issueObj := &issuepb.Issue{
		IssueId:     "i123",
		Summary:     "Fix login",
		Description: "Fix the login issue",
		Status:      issuepb.IssueStatus_ASSIGNED,
		Resolution:  issuepb.IssueResolution_FIXED,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		ProjectId:   "p456",
		AssigneeId:  "u789",
	}

	// Corresponding DB model before update
	issueModel := models.Issue{
		IssueID:    "i123",
		CreateDate: time.Now(),
		ModifyDate: time.Now(),
	}

	tests := []struct {
		name       string
		input      *issuepb.Issue
		setupMocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name:  "update success",
			input: issueObj,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueObj.IssueId).Run(func(args mock.Arguments) {
					m := args.Get(0).(*models.Issue)
					*m = issueModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name:  "issue not found",
			input: issueObj,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueObj.IssueId).
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name:  "unexpected db error on fetch",
			input: issueObj,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueObj.IssueId).
					Return(&gorm.DB{Error: errors.New("db down")})
			},
			wantErr: true,
		},
		{
			name:  "db error on save",
			input: issueObj,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueObj.IssueId).Run(func(args mock.Arguments) {
					m := args.Get(0).(*models.Issue)
					*m = issueModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: errors.New("write failed")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgIssueRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.Update(ctx, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.input.Summary, res.Summary)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgIssueRepo_Delete(t *testing.T) {
	ctx := context.Background()
	issueID := "i123"
	assigneeID := "u456"

	issueModel := models.Issue{
		IssueID:     issueID,
		Summary:     "Fix bug",
		Description: "Fix login crash",
		// You're taking a Protobuf enum (iss.Status) and converting it into a string
		Status:     issuepb.IssueStatus_name[int32(issuepb.IssueStatus_ASSIGNED)],
		Resolution: issuepb.IssueResolution_name[int32(issuepb.IssueResolution_FIXED)],
		Type:       issuepb.IssueType_name[int32(issuepb.IssueType_BUG)],
		Priority:   issuepb.IssuePriority_name[int32(issuepb.IssuePriority_CRITICAL)],
		ProjectID:  "p789",
		AssigneeID: &assigneeID,
	}

	tests := []struct {
		name       string
		setupMocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name: "successful delete",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueID).Run(func(args mock.Arguments) {
					m := args.Get(0).(*models.Issue)
					*m = issueModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name: "issue not found",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueID).
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name: "db fetch error",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueID).
					Return(&gorm.DB{Error: errors.New("db failure")})
			},
			wantErr: true,
		},
		{
			name: "db delete error",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "issue_id = ?", issueID).Run(func(args mock.Arguments) {
					m := args.Get(0).(*models.Issue)
					*m = issueModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: errors.New("delete fail")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgIssueRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.Delete(ctx, issueID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, issueModel.IssueID, res.IssueId)
				assert.Equal(t, issueModel.Summary, res.Summary)
				assert.Equal(t, issueModel.Description, res.Description)
				assert.Equal(t, issueModel.ProjectID, res.ProjectId)
				assert.Equal(t, *issueModel.AssigneeID, res.AssigneeId)
			}

			mockDB.AssertExpectations(t)
		})
	}
}
