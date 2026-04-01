package domain

import (
	"fmt"

	"gorm.io/gorm"
)

type User struct {
	Name     string `json:"name" gorm:"not null;size:100"`
	Username string `json:"username" gorm:"unique;not null"`
	Email    string `json:"email" gorm:"uniqueIndex;not null;size:100"`
	Password string `json:"-" gorm:"not null"`
	Phone    string `json:"phone" gorm:"size:20"`
	Status   string `json:"status" gorm:"type:varchar(20);default:'active';not null"`
	Partai   string `json:"partai" gorm:"type:varchar(20);default:'independent';not null"`
	Roles    []Role `json:"roles" gorm:"many2many:user_roles;"`
	BaseModel
}

func (User) TableName() string {
	return "users"
}

func (u *User) AfterCreate(tx *gorm.DB) error {
	var standardUser Role
	if err := tx.Where("code = ?", USER_ROLE_CODE).First(&standardUser).Error; err != nil {
		// If USER role doesn't exist, skip role assignment
		// This allows user creation even before roles are seeded
		return nil
	}
	err := tx.Model(&User{}).Where("id = ?", u.ID).Association("Roles").Append(&standardUser)
	if err != nil {
		return err
	}
	return nil
}

func (u *User) ToUserResponse() map[string]any {
	var roles []string
	for _, r := range u.Roles {
		roles = append(roles, fmt.Sprintf("%s", r.Code))
	}
	return map[string]any{
		"name":     u.Name,
		"username": u.Username,
		"email":    u.Email,
		"phone":    u.Phone,
		"status":   u.Status,
		"roles":    roles,
	}
}

// func (u *User) GetPermissionMaps() map[string]bool {
// 	permMap := make(map[string]bool)
// 	for _, role := range u.Roles {
// 		for _, p := range role.Permissions {
// 			menuID := ""
// 			if p.MenuID != nil {
// 				menuID = strings.ReplaceAll(*p.MenuID, ".", "/")
// 			}

// 			// Create the permission string
// 			permStr := fmt.Sprintf("%s:%s", menuID, p.Action)

// 			// 2. Add to map (automatically handles uniqueness)
// 			permMap[permStr] = true
// 		}
// 	}
// 	return permMap
// }
