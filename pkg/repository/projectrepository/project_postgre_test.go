package projectrepository

import (
	"context"
	"errors"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/dbmocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestPgProjectRepo_Create(t *testing.T) {
	ctx := context.Background()

	projectObj := &projectpb.Project{
		ProjectId:   "p123",
		Name:        "issue tracker",
		Description: "tracks issue",
	}

	tests := []struct {
		name          string
		project       *projectpb.Project
		setupmocks    func(mdb *dbmocks.MockDBExecutor)
		wantErr       bool
		wantProjectID string
	}{
		{
			name:    "project create success",
			project: projectObj,
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Project")).Return(&gorm.DB{Error: nil})
			},
			wantErr:       false,
			wantProjectID: "p123",
		},
		{
			name:    "project create fail",
			project: projectObj,
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Project")).Return(&gorm.DB{Error: errors.New("project create failed")})
			},
			wantErr: true,
		},
		{
			name: "project id nil",
			project: &projectpb.Project{
				ProjectId:   "",
				Name:        "project 1",
				Description: "description",
			},
			setupmocks: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.Project")).Run(func(args mock.Arguments) {
					x := args.Get(0).(*models.Project)
					x.ProjectID = "generated123"
				}).Return(&gorm.DB{Error: nil})
			},
			wantErr:       false,
			wantProjectID: "generated123",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(dbmocks.MockDBExecutor)
			repo := NewPgProjectRepo(mockRepo)
			tt.setupmocks(mockRepo)
			res, err := repo.Create(ctx, tt.project)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPgProjectRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	pid := "p123"
	projectObj := &models.Project{
		ProjectID:   pid,
		Name:        "name",
		Description: "description",
	}

	tests := []struct {
		name       string
		projectID  string
		setupmocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name:      "get success",
			projectID: pid,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Project"), "project_id = ?", projectObj.ProjectID).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = *projectObj
				}).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name:      "get failed",
			projectID: pid,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Project"), "project_id = ?", projectObj.ProjectID).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = *projectObj
				}).Return(&gorm.DB{Error: errors.New("get failed")})
			},
			wantErr: true,
		},
		{
			name:      "get returned nil",
			projectID: pid,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.AnythingOfType("*models.Project"), "project_id = ?", projectObj.ProjectID).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = *projectObj
				}).Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(dbmocks.MockDBExecutor)
			repo := NewPgProjectRepo(mockRepo)
			tt.setupmocks(mockRepo)
			res, err := repo.GetByID(ctx, tt.projectID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.projectID, res.ProjectId)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPgProjectRepo_List(t *testing.T) {
	ctx := context.Background()

	projectList := &[]models.Project{
		{
			ProjectID: "p123",
			Name:      "issue tracrer",
		},
	}

	tests := []struct {
		name       string
		setupmocks func(*dbmocks.MockDBExecutor)
		wantList   *[]projectpb.Project
		wantErr    bool
	}{
		{
			name: "list project success",
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("Find", mock.Anything).Run(func(args mock.Arguments) {
					x := args.Get(0).(*[]models.Project)
					*x = *projectList
				}).Return(&gorm.DB{Error: nil})
			},
			wantList: &[]projectpb.Project{
				{
					ProjectId: "p123",
					Name:      "issue tracker",
				},
			},
			wantErr: false,
		},
		{
			name: "list project failed",
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("Find", mock.Anything).Return(&gorm.DB{Error: errors.New("db failed to list projects")})
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(dbmocks.MockDBExecutor)
			repo := NewPgProjectRepo(mockRepo)
			tt.setupmocks(mockRepo)
			res, err := repo.List(ctx)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestPgProjectRepo_Update(t *testing.T) {
	ctx := context.Background()

	projectObj := &projectpb.Project{
		ProjectId: "p123",
		Name:      "issue tracker",
	}

	projectModel := models.Project{
		ProjectID: "p123",
		Name:      "issue",
	}
	tests := []struct {
		name       string
		project    *projectpb.Project
		setupmocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name:    "update success",
			project: projectObj,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectObj.ProjectId).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = projectModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name: "update failed",
			project: projectObj,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectObj.ProjectId).Return(&gorm.DB{Error: errors.New("failed")})
				// md.On("Save", mock.Anything).Return(&gorm.DB{Error: errors.New("failed")})
			},
			wantErr: true,
		},
		{
			name: "update failed",
			project: projectObj,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectObj.ProjectId).Return(&gorm.DB{Error:gorm.ErrRecordNotFound})
				// md.On("Save", mock.Anything).Return(&gorm.DB{Error: errors.New("failed")})
			},
			wantErr: true,
		},
		{
			name: "update failed",
			project: projectObj,
			setupmocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectObj.ProjectId).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = projectModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: errors.New("failed")})
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgProjectRepo(mockDB)

			tt.setupmocks(mockDB)

			res, err := repo.Update(ctx, tt.project)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.project.Name, res.Name)
			}

			mockDB.AssertExpectations(t)
		})
	}

}

func TestPgProjectRepo_Delete(t *testing.T) {
	ctx := context.Background()
	projectID := "p123"

	projectModel := models.Project{
		ProjectID:   projectID,
		Name:        "Apollo",
		Description: "Moon mission tracker",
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
				md.On("First", mock.Anything, "project_id = ?", projectID).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = projectModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name: "project not found",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectID).
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name: "error on fetch",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectID).
					Return(&gorm.DB{Error: errors.New("db crash")})
			},
			wantErr: true,
		},
		{
			name: "error on delete",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "project_id = ?", projectID).Run(func(args mock.Arguments) {
					p := args.Get(0).(*models.Project)
					*p = projectModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: errors.New("delete failed")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgProjectRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.Delete(ctx, projectID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, projectModel.ProjectID, res.ProjectId)
				assert.Equal(t, projectModel.Name, res.Name)
				assert.Equal(t, projectModel.Description, res.Description)
			}

			mockDB.AssertExpectations(t)
		})
	}
}
