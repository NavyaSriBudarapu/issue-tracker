package models

type User struct {
    UserID       string `gorm:"column:user_id;type:uuid;primaryKey;default:uuid_generate_v4()"`
    FirstName    string `gorm:"column:first_name;type:varchar(50);not null"`
    LastName     string `gorm:"column:last_name;type:varchar(50);not null"`
    EmailAddress string `gorm:"column:email_address;type:varchar(100);unique;not null"`
}

// TableName tells GORM the exact table name to use
func (User) TableName() string {
    return "users"
}
