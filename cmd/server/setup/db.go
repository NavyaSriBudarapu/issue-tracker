// package setup

// import (
// 	"fmt"
// 	"time"

// 	"git.epam.com/go-language-global-mentoring-program/loggers"
// 	"git.epam.com/go-language-global-mentoring-program/pkg/config"
// 	"git.epam.com/go-language-global-mentoring-program/pkg/models"
// 	"go.uber.org/zap"
// 	"gorm.io/driver/postgres"
// 	"gorm.io/gorm"
// )

// func InitPostgresDB(cfg *config.Config) *gorm.DB {
// 	dsn := fmt.Sprintf(
// 		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
// 		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
// 	)

// 	var db *gorm.DB
// 	var err error

// 	const maxAttempts = 10
// 	for i := 1; i <= maxAttempts; i++ {
// 		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
// 		if err == nil {
// 			// Successfully connected
// 			break
// 		}

// 		loggers.Logger.Warn("failed to connect to PostgreSQL, retrying...",
// 			zap.Int("attempt", i),
// 			zap.Error(err),
// 		)

// 		// Wait before retrying
// 		time.Sleep(2 * time.Second)
// 	}

// 	if err != nil {
// 		loggers.Logger.Fatal("could not connect to PostgreSQL after retries", zap.Error(err))
// 	}

// 	// After successful DB connection
// 	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)

// 	db.Exec(`DO $$ BEGIN
//     CREATE TYPE issue_status AS ENUM ('NEW', 'ASSIGNED', 'IN_PROGRESS', 'RESOLVED', 'CLOSED', 'REOPENED');
// 	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

// 	db.Exec(`DO $$ BEGIN
//     CREATE TYPE issue_resolution AS ENUM ('RESOLUTION_UNSPECIFIED', 'FIXED', 'INVALID', 'WONTFIX', 'WORKSFORME');
// 	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

// 	db.Exec(`DO $$ BEGIN
//     CREATE TYPE issue_type AS ENUM ('COSMETIC', 'BUG', 'FEATURE', 'PERFORMANCE');
// 	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

// 	db.Exec(`DO $$ BEGIN
//     CREATE TYPE issue_priority AS ENUM ('CRITICAL', 'MAJOR', 'IMPORTANT', 'MINOR');
// 	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

// 	// Now AutoMigrate
// 	err = db.AutoMigrate(&models.User{}, &models.Project{})
// 	// ...
// 	err = db.AutoMigrate(&models.Issue{})

// 	db.Exec(`
// 	ADD CONSTRAINT fk_project FOREIGN KEY (project_id)
// 	REFERENCES projects (project_id)
// 	ON DELETE CASCADE ON UPDATE CASCADE;
// 	ALTER TABLE issues
// `)

// 	db.Exec(`
// 	ADD CONSTRAINT fk_assignee_user FOREIGN KEY (assignee_id)
// 	REFERENCES users (user_id)
// 	ON DELETE SET NULL;
// 	ALTER TABLE issues
// `)

//		return db
//	}
package setup

import (
	"fmt"
	"time"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/config"
	"git.epam.com/go-language-global-mentoring-program/pkg/models"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgresDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	var db *gorm.DB
	var err error

	const maxAttempts = 10
	for i := 1; i <= maxAttempts; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		loggers.Logger.Warn("failed to connect to PostgreSQL, retrying...",
			zap.Int("attempt", i),
			zap.Error(err),
		)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		loggers.Logger.Fatal("could not connect to PostgreSQL after retries", zap.Error(err))
	}

	// Enable UUID extension
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)

	// Enums
	db.Exec(`DO $$ BEGIN
		CREATE TYPE issue_status AS ENUM ('NEW', 'ASSIGNED', 'IN_PROGRESS', 'RESOLVED', 'CLOSED', 'REOPENED');
	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

	db.Exec(`DO $$ BEGIN
		CREATE TYPE issue_resolution AS ENUM ('RESOLUTION_UNSPECIFIED', 'FIXED', 'INVALID', 'WONTFIX', 'WORKSFORME');
	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

	db.Exec(`DO $$ BEGIN
		CREATE TYPE issue_type AS ENUM ('COSMETIC', 'BUG', 'FEATURE', 'PERFORMANCE');
	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

	db.Exec(`DO $$ BEGIN
		CREATE TYPE issue_priority AS ENUM ('CRITICAL', 'MAJOR', 'IMPORTANT', 'MINOR');
	EXCEPTION WHEN duplicate_object THEN null; END $$;`)

	err = db.AutoMigrate(&models.User{}, &models.Project{})
	if err != nil {
		loggers.Logger.Fatal("AutoMigrate failed", zap.Error(err))
	}

	err = db.AutoMigrate(&models.Issue{})
	if err != nil {
		loggers.Logger.Fatal("AutoMigrate failed", zap.Error(err))
	}

	// Correct foreign key constraints
	db.Exec(`
DO $$
BEGIN
	IF NOT EXISTS (
		SELECT 1 FROM pg_constraint WHERE conname = 'fk_project'
	) THEN
		ALTER TABLE issues
		ADD CONSTRAINT fk_project FOREIGN KEY (project_id)
		REFERENCES projects (project_id)
		ON DELETE CASCADE ON UPDATE CASCADE;
	END IF;
END
$$;
`)

	db.Exec(`
DO $$
BEGIN
	IF NOT EXISTS (
		SELECT 1 FROM pg_constraint WHERE conname = 'fk_assignee_user'
	) THEN
		ALTER TABLE issues
		ADD CONSTRAINT fk_assignee_user FOREIGN KEY (assignee_id)
		REFERENCES users (user_id)
		ON DELETE SET NULL;
	END IF;
END
$$;
`)

	return db
}
