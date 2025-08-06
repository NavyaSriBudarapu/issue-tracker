package repositoryuser

import (
	"context"
	"errors"

	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/dbinterface"
	"gorm.io/gorm"
)

type PgUserRepo struct {
	// db *gorm.DB
	db dbinterface.DBExecutor
}

func NewPgUserRepo(db dbinterface.DBExecutor) *PgUserRepo {
	return &PgUserRepo{db: db}
}

func (r *PgUserRepo) Create(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	//map protobuf user to gorm model User
	userModel := models.User{
		UserID:       u.UserId, // Copy protobuf UserId to model's UserID field
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		EmailAddress: u.EmailAddress,
	}

	// save using GORM
	// .Create(&userModel) is a GORM built-in method that inserts a new record into the DB.
	result := r.db.WithContext(ctx).Create(&userModel)
	if result.Error != nil {
		return nil, result.Error
	}

	// update the protobuf user with generated id (if it is empty)
	if u.UserId == "" {
		u.UserId = userModel.UserID
	}

	return u, nil
}

func (r *PgUserRepo) GetByID(ctx context.Context, id string) (*userpb.User, error) {
	var userModel models.User

	//find the user by primary key
	result := r.db.WithContext(ctx).First(&userModel, "user_id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}

	//Map GORM model back to protobuf user
	user := &userpb.User{
		UserId:       userModel.UserID,
		FirstName:    userModel.FirstName,
		LastName:     userModel.LastName,
		EmailAddress: userModel.EmailAddress,
	}

	return user, nil
}

func (r *PgUserRepo) GetByEmail(ctx context.Context, email string) (*userpb.User, error) {
	var userModel models.User

	result := r.db.WithContext(ctx).First(&userModel, "email_address = ?", email)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}

	user := &userpb.User{
		UserId:       userModel.UserID,
		FirstName:    userModel.FirstName,
		LastName:     userModel.LastName,
		EmailAddress: userModel.EmailAddress,
	}

	return user, nil
}

func (r *PgUserRepo) List(ctx context.Context) ([]*userpb.User, error) {
	var userModels []models.User

	result := r.db.WithContext(ctx).Find(&userModels)
	if result.Error != nil {
		return nil, result.Error
	}

	users := make([]*userpb.User, 0, len(userModels))
	for _, userModel := range userModels {
		users = append(users, &userpb.User{
			UserId:       userModel.UserID,
			FirstName:    userModel.FirstName,
			LastName:     userModel.LastName,
			EmailAddress: userModel.EmailAddress,
		})
	}

	return users, nil
}

func (r *PgUserRepo) Update(ctx context.Context, u *userpb.User) (*userpb.User, error) {
	var userModel models.User

	// Find existing user by ID
	result := r.db.WithContext(ctx).First(&userModel, "user_id = ?", u.UserId)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}

	// Update fields
	userModel.FirstName = u.FirstName
	userModel.LastName = u.LastName
	userModel.EmailAddress = u.EmailAddress

	// Save changes
	saveResult := r.db.WithContext(ctx).Save(&userModel)
	if saveResult.Error != nil {
		return nil, saveResult.Error
	}

	// Map back to protobuf user
	updatedUser := &userpb.User{
		UserId:       userModel.UserID,
		FirstName:    userModel.FirstName,
		LastName:     userModel.LastName,
		EmailAddress: userModel.EmailAddress,
	}

	return updatedUser, nil
}

func (r *PgUserRepo) Delete(ctx context.Context, id string) (*userpb.User, error) {
	var userModel models.User

	// Find user by ID
	result := r.db.WithContext(ctx).First(&userModel, "user_id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}

	// Delete user
	delResult := r.db.WithContext(ctx).Delete(&userModel)
	if delResult.Error != nil {
		return nil, delResult.Error
	}

	// Return deleted user info
	deletedUser := &userpb.User{
		UserId:       userModel.UserID,
		FirstName:    userModel.FirstName,
		LastName:     userModel.LastName,
		EmailAddress: userModel.EmailAddress,
	}

	return deletedUser, nil
}
