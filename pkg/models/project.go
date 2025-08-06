package models

type Project struct {
    ProjectID   string `gorm:"column:project_id;type:uuid;primaryKey;default:uuid_generate_v4()"`
    Name        string `gorm:"column:name;type:varchar(50);not null"`
    Description string `gorm:"column:description;type:varchar(200);not null"`
}


// TableName tells GORM the exact table name to use
func (Project) TableName() string {
	return "projects"
}
