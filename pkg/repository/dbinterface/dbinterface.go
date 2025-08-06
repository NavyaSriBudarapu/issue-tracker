package dbinterface

import (
	"context"

	"gorm.io/gorm"
)

// Define an interface for DB operations you use
type DBExecutor interface {
	Create(value interface{}) *gorm.DB
	First(dest interface{}, conds ...interface{}) *gorm.DB
	Find(dest interface{}, conds ...interface{}) *gorm.DB
	Save(value interface{}) *gorm.DB
	Delete(value interface{}, conds ...interface{}) *gorm.DB
	WithContext(ctx context.Context) DBExecutor
	Model(value interface{}) *gorm.DB // Add this line

}

// Wrap gorm.DB to implement this interface
type GormDBWrapper struct {
	Db *gorm.DB
}

func (g *GormDBWrapper) Create(value interface{}) *gorm.DB {
	return g.Db.Create(value)
}

func (g *GormDBWrapper) First(dest interface{}, conds ...interface{}) *gorm.DB {
	return g.Db.First(dest, conds...)
}

func (g *GormDBWrapper) Find(dest interface{}, conds ...interface{}) *gorm.DB {
	return g.Db.Find(dest, conds...)
}

func (g *GormDBWrapper) Save(value interface{}) *gorm.DB {
	return g.Db.Save(value)
}

func (g *GormDBWrapper) Delete(value interface{}, conds ...interface{}) *gorm.DB {
	return g.Db.Delete(value, conds...)
}

func (g *GormDBWrapper) WithContext(ctx context.Context) DBExecutor {
	return &GormDBWrapper{Db: g.Db.WithContext(ctx)}
}

func (g *GormDBWrapper) Model(value interface{}) *gorm.DB {
	return g.Db.Model(value)
}
