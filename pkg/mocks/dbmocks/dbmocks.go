package dbmocks

import (
	"context"

	"git.epam.com/go-language-global-mentoring-program/pkg/repository/dbinterface"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockDBExecutor is a testify mock for dbinterface.DBExecutor
type MockDBExecutor struct {
	mock.Mock
}

// Implement all DBExecutor methods, delegating to testify's mock

func (m *MockDBExecutor) Create(value interface{}) *gorm.DB {
	args := m.Called(value)
	// The test can set this return value, cast it here:
	return args.Get(0).(*gorm.DB)
}

func (m *MockDBExecutor) First(dest interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(append([]interface{}{dest}, conds...)...)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDBExecutor) Find(dest interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(append([]interface{}{dest}, conds...)...)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDBExecutor) Save(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDBExecutor) Delete(value interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(append([]interface{}{value}, conds...)...)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDBExecutor) WithContext(ctx context.Context) dbinterface.DBExecutor {
	args := m.Called(ctx)
	return args.Get(0).(dbinterface.DBExecutor)
}

func (m *MockDBExecutor) Model(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}
