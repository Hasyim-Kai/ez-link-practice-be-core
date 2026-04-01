package domain

var SUPER_ADMIN_ROLE_CODE = "ADMIN"
var EDITOR_ROLE_CODE = "EDITOR"
var USER_ROLE_CODE = "USER"
var VIEWER_ROLE_CODE = "VIEWER"

type Role struct {
	Code        string `gorm:"size:30;not null;unique" json:"code"`
	Name        string `gorm:"size:50;not null" json:"name,omitempty"`
	Description string `gorm:"size:255;not null" json:"description,omitempty"`

	Users []User `gorm:"many2many:user_roles;" json:"users,omitempty"`
	BaseModel
}

func (Role) TableName() string {
	return "roles"
}

func (role *Role) ToRoleIdArray() []string {
	res := make([]string, len(role.Users))
	for i, item := range role.Users {
		res[i] = item.ID
	}
	return res
}
