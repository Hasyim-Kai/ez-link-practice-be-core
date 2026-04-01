package domain

// Role model untuk authentication
type UserRole struct {
	UserID uint `json:"user_id" gorm:"primaryKey"`
	RoleID uint `json:"role_id" gorm:"primaryKey"`
}

// TableName menentukan nama table di database
func (UserRole) TableName() string {
	return "user_roles"
}
