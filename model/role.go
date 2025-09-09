package model

import "gorm.io/gorm"

// Role struct
type Role struct {
	gorm.Model
	Name        string `gorm:"uniqueIndex;not null"`
	Description string

	Users       []User       `gorm:"many2many:user_roles" json:"roles"`
	Permissions []Permission `gorm:"many2many:role_permissions"`
}
