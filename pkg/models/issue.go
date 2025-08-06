package models

import "time"

type Issue struct {
	IssueID    string    `gorm:"column:issue_id;type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreateDate time.Time `gorm:"column:create_date;type:timestamp with time zone;not null;default:now()"`
	ModifyDate time.Time `gorm:"column:modify_date;type:timestamp with time zone;not null;default:now()"`

	Summary     string `gorm:"column:summary;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:varchar(1000);not null"`

	Status     string `gorm:"column:status;type:issue_status;not null"`
    Resolution string `gorm:"column:resolution;type:issue_resolution;not null;default:'RESOLUTION_UNSPECIFIED'"`
    Type       string `gorm:"column:type;type:issue_type;not null"`
    Priority   string `gorm:"column:priority;type:issue_priority;not null"`

	ProjectID string `gorm:"column:project_id;type:uuid;not null"`
	AssigneeID *string `gorm:"column:assignee_id;type:uuid"`

	Project  Project `gorm:"foreignKey:ProjectID;references:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Assignee *User   `gorm:"foreignKey:AssigneeID;references:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`

}

// Overrides GORM's default table name
func (Issue) TableName() string {
	return "issues"
}
