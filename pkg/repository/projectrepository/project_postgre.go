package projectrepository

import (
	"context"
	"errors"

	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/dbinterface"
	"gorm.io/gorm"
)

type PgProjectRepo struct {
	db dbinterface.DBExecutor
}

func NewPgProjectRepo(db dbinterface.DBExecutor) *PgProjectRepo {
	return &PgProjectRepo{db: db}
}

func (r *PgProjectRepo) Create(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	//gRPC projectpb.Project Convert to models.Project to match DB schema.
	projectModel := models.Project{
		ProjectID:   p.ProjectId,
		Name:        p.Name,
		Description: p.Description,
	}

	result := r.db.WithContext(ctx).Create(&projectModel)
	if result.Error != nil {
		return nil, result.Error
	}

	if p.ProjectId == "" {
		p.ProjectId = projectModel.ProjectID
	}

	return p, nil
}

func (r *PgProjectRepo) GetByID(ctx context.Context, id string) (*projectpb.Project, error) {
	var projectModel models.Project
	result := r.db.WithContext(ctx).First(&projectModel, "project_id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, result.Error
	}

	project := &projectpb.Project{
		ProjectId:   projectModel.ProjectID,
		Name:        projectModel.Name,
		Description: projectModel.Description,
	}

	return project, nil
}

func (r *PgProjectRepo) List(ctx context.Context) ([]*projectpb.Project, error) {
	var projectModels []models.Project

	result := r.db.WithContext(ctx).Find(&projectModels)
	if result.Error != nil {
		return nil, result.Error
	}

	projects := make([]*projectpb.Project, 0, len(projectModels))
	for _, projectModel := range projectModels {
		projects = append(projects, &projectpb.Project{
			ProjectId:   projectModel.ProjectID,
			Name:        projectModel.Name,
			Description: projectModel.Description,
		})
	}

	return projects, nil
}

func (r *PgProjectRepo) Update(ctx context.Context, p *projectpb.Project) (*projectpb.Project, error) {
	var projectModel models.Project

	// Find existing project by ID
	result := r.db.WithContext(ctx).First(&projectModel, "project_id = ?", p.ProjectId)
	if result.Error != nil {
		if errors.Is(gorm.ErrRecordNotFound, result.Error) {
			return nil, errors.New("project not found")
		}
		return nil, result.Error
	}

	// Update fields
	projectModel.Name = p.Name
	projectModel.Description = p.Description

	// Save changes
	saveResult := r.db.WithContext(ctx).Save(&projectModel)
	if saveResult.Error != nil {
		return nil, saveResult.Error
	}

	// Map back to protobuf user
	updatedProject := &projectpb.Project{
		ProjectId:   projectModel.ProjectID,
		Name:        projectModel.Name,
		Description: projectModel.Description,
	}

	return updatedProject, nil
}

func (r *PgProjectRepo) Delete(ctx context.Context, id string) (*projectpb.Project, error) {
	var projectModel models.Project

	//find existing or not
	result := r.db.WithContext(ctx).First(&projectModel, "project_id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, result.Error
	}

	//delete project
	delResult := r.db.WithContext(ctx).Delete(&projectModel)
	if delResult.Error != nil {
		return nil, delResult.Error
	}

	// Return deleted user info
	deletedUser := &project.Project{
		ProjectId:   projectModel.ProjectID,
		Name:        projectModel.Name,
		Description: projectModel.Description,
	}

	return deletedUser, nil

}

func (r *PgProjectRepo) GetIssueIDsByProjectID(ctx context.Context, projectID string) ([]string, error) {
	var issueIDs []string

	// Query to extract issue IDs for a given project ID using Model
	err := r.db.WithContext(ctx).
		Model(&models.Issue{}).             // Specify the Issue model
		Where("project_id = ?", projectID). // Filter by project_id
		Pluck("issue_id", &issueIDs).       // Extract only the issue_id column
		Error                               // Handle error
	// SELECT issue_id FROM issues WHERE project_id = 'abc-123';

	if err != nil {
		return nil, err
	}

	return issueIDs, nil
}
