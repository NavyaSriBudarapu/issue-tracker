package repositoryuser

import (
	"context"
	"errors"
	"testing"

	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/dbmocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"gorm.io/gorm"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPgUserRepo_Create(t *testing.T) {
	ctx := context.Background()

	inputUserWithID := &userpb.User{
		UserId:       "u123",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	inputUserNoID := &userpb.User{
		UserId:       "", // simulate new user, ID should be set by DB
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	tests := []struct {
		name       string
		input      *userpb.User
		mockSetup  func(mdb *dbmocks.MockDBExecutor)
		wantErr    bool
		wantUserID string // expected user ID after create
	}{
		{
			name:  "success with existing user ID",
			input: inputUserWithID,
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				// Expect WithContext to be called and return the mock itself
				mdb.On("WithContext", ctx).Return(mdb)
				// when Create() is called with any pointer to a models.User (not a specific value, just the correct type), respond with this fake result.
				mdb.On("Create", mock.AnythingOfType("*models.User")).Return(&gorm.DB{Error: nil})
			},
			wantErr:    false,
			wantUserID: "u123", // no change expected
		},
		{
			name:  "success with empty user ID - ID set by DB",
			input: inputUserNoID,
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.User")).Run(func(args mock.Arguments) {
					arg := args.Get(0).(*models.User) // <-- this is the &userModel passed
					arg.UserID = "generated123"       // <-- pretend DB generated this ID
				}).Return(&gorm.DB{Error: nil})
			},
			wantErr:    false,
			wantUserID: "generated123",
		},
		{
			name:  "DB create returns error",
			input: inputUserWithID,
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("Create", mock.AnythingOfType("*models.User")).Return(&gorm.DB{Error: errors.New("db failure")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			tt.mockSetup(mockDB)

			repo := NewPgUserRepo(mockDB)
			res, err := repo.Create(ctx, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.wantUserID, res.UserId)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgUserRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	existingID := "u123"

	expectedModel := models.User{
		UserID:       existingID,
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
	}

	tests := []struct {
		name      string
		inputID   string
		mockSetup func(mdb *dbmocks.MockDBExecutor)
		wantUser  *userpb.User
		wantErr   bool
	}{
		{
			name:    "user found successfully",
			inputID: existingID,
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("First", mock.AnythingOfType("*models.User"), "user_id = ?", existingID).
					Run(func(args mock.Arguments) {
						arg := args.Get(0).(*models.User)
						*arg = expectedModel
					}).
					Return(&gorm.DB{Error: nil})
			},
			wantUser: &userpb.User{
				UserId:       "u123",
				FirstName:    "Navya",
				LastName:     "Sri",
				EmailAddress: "navya@example.com",
			},
			wantErr: false,
		},
		{
			name:    "user not found",
			inputID: "notfound",
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("First", mock.AnythingOfType("*models.User"), "user_id = ?", "notfound").
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantUser: nil,
			wantErr:  true,
		},
		{
			name:    "generic db error",
			inputID: "dberror",
			mockSetup: func(mdb *dbmocks.MockDBExecutor) {
				mdb.On("WithContext", ctx).Return(mdb)
				mdb.On("First", mock.AnythingOfType("*models.User"), "user_id = ?", "dberror").
					Return(&gorm.DB{Error: errors.New("db failure")})
			},
			wantUser: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			tt.mockSetup(mockDB)

			repo := NewPgUserRepo(mockDB)
			result, err := repo.GetByID(ctx, tt.inputID)

			if tt.wantErr {
				assert.Nil(t, result)
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantUser, result)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgUserRepo_GetByEmail(t *testing.T) {
	ctx := context.Background()
	email := "test@example.com"

	userModel := models.User{
		UserID:       "u123",
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: email,
	}

	tests := []struct {
		name       string
		setupMocks func(*dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name: "success",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "email_address = ?", email).Run(func(args mock.Arguments) {
					m := args.Get(0).(*models.User)
					*m = userModel
				}).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name: "user not found",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "email_address = ?", email).
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name: "db error",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "email_address = ?", email).
					Return(&gorm.DB{Error: errors.New("db down")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgUserRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.GetByEmail(ctx, email)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, userModel.UserID, res.UserId)
				assert.Equal(t, userModel.FirstName, res.FirstName)
				assert.Equal(t, userModel.LastName, res.LastName)
				assert.Equal(t, userModel.EmailAddress, res.EmailAddress)
			}

			mockDB.AssertExpectations(t)
		})
	}
}


func TestPgUserRepo_List(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func(*dbmocks.MockDBExecutor)
		wantUsers []*userpb.User
		wantErr   bool
	}{
		{
			name: "successfully list users",
			setupMock: func(m *dbmocks.MockDBExecutor) {
				userModels := []models.User{
					{
						UserID:       "u1",
						FirstName:    "John",
						LastName:     "Doe",
						EmailAddress: "john@example.com",
					},
					{
						UserID:       "u2",
						FirstName:    "Jane",
						LastName:     "Smith",
						EmailAddress: "jane@example.com",
					},
				}
				m.On("WithContext", ctx).Return(m)
				m.On("Find", mock.Anything).Run(func(args mock.Arguments) {
					ptr := args.Get(0).(*[]models.User)
					*ptr = userModels
				}).Return(&gorm.DB{Error: nil})
			},
			wantUsers: []*userpb.User{
				{
					UserId:       "u1",
					FirstName:    "John",
					LastName:     "Doe",
					EmailAddress: "john@example.com",
				},
				{
					UserId:       "u2",
					FirstName:    "Jane",
					LastName:     "Smith",
					EmailAddress: "jane@example.com",
				},
			},
			wantErr: false,
		},
		{
			name: "db returns error",
			setupMock: func(m *dbmocks.MockDBExecutor) {
				m.On("WithContext", ctx).Return(m)
				m.On("Find", mock.Anything).Return(&gorm.DB{
					Error: errors.New("db failed"),
				})
			},
			wantUsers: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			tt.setupMock(mockDB)

			repo := NewPgUserRepo(mockDB)
			users, err := repo.List(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, users)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantUsers, users)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgUserRepo_Update(t *testing.T) {
	ctx := context.Background()

	// Sample input and model
	userProto := &userpb.User{
		UserId:       "u123",
		FirstName:    "Updated",
		LastName:     "User",
		EmailAddress: "updated@example.com",
	}
	existingModel := models.User{
		UserID:       "u123",
		FirstName:    "Old",
		LastName:     "Name",
		EmailAddress: "old@example.com",
	}

	tests := []struct {
		name       string
		input      *userpb.User
		setupMocks func(md *dbmocks.MockDBExecutor)
		wantErr    bool
	}{
		{
			name:  "update user success",
			input: userProto,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				// First call to fetch existing user
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userProto.UserId).Run(func(args mock.Arguments) {
					u := args.Get(0).(*models.User)
					*u = existingModel
				}).Return(&gorm.DB{Error: nil})

				// Save updated user
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name:  "user not found",
			input: userProto,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userProto.UserId).Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name:  "db error on save",
			input: userProto,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userProto.UserId).Run(func(args mock.Arguments) {
					u := args.Get(0).(*models.User)
					*u = existingModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Save", mock.Anything).Return(&gorm.DB{Error: errors.New("db error on save")})
			},
			wantErr: true,
		},
		{
			name:  "unexpected db error on fetch",
			input: userProto,
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userProto.UserId).
					Return(&gorm.DB{Error: errors.New("unexpected db error")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgUserRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.Update(ctx, tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, tt.input.FirstName, res.FirstName)
				assert.Equal(t, tt.input.EmailAddress, res.EmailAddress)
			}

			mockDB.AssertExpectations(t)
		})
	}
}

func TestPgUserRepo_Delete(t *testing.T) {
	ctx := context.Background()
	userID := "u123"

	userModel := models.User{
		UserID:       userID,
		FirstName:    "Navya",
		LastName:     "Sri",
		EmailAddress: "navya@example.com",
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
				md.On("First", mock.Anything, "user_id = ?", userID).Run(func(args mock.Arguments) {
					u := args.Get(0).(*models.User)
					*u = userModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: nil})
			},
			wantErr: false,
		},
		{
			name: "user not found",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userID).
					Return(&gorm.DB{Error: gorm.ErrRecordNotFound})
			},
			wantErr: true,
		},
		{
			name: "unexpected error on fetch",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userID).
					Return(&gorm.DB{Error: errors.New("db down")})
			},
			wantErr: true,
		},
		{
			name: "error on delete",
			setupMocks: func(md *dbmocks.MockDBExecutor) {
				md.On("WithContext", ctx).Return(md)
				md.On("First", mock.Anything, "user_id = ?", userID).Run(func(args mock.Arguments) {
					u := args.Get(0).(*models.User)
					*u = userModel
				}).Return(&gorm.DB{Error: nil})
				md.On("Delete", mock.Anything).Return(&gorm.DB{Error: errors.New("delete failed")})
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(dbmocks.MockDBExecutor)
			repo := NewPgUserRepo(mockDB)

			tt.setupMocks(mockDB)

			res, err := repo.Delete(ctx, userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, userModel.UserID, res.UserId)
				assert.Equal(t, userModel.FirstName, res.FirstName)
				assert.Equal(t, userModel.LastName, res.LastName)
				assert.Equal(t, userModel.EmailAddress, res.EmailAddress)
			}

			mockDB.AssertExpectations(t)
		})
	}
}
