package model

import (
	"gorm.io/gorm"
)

// User struct
type User struct {
	gorm.Model
	Username  string `gorm:"uniqueIndex;not null" json:"username"`
	Password  string `gorm:"not null" json:"password"`
	Email     string `gorm:"uniqueIndex;not null" json:"email"`
	Names     string `json:"names"`
	FirstName string
	LastName  string

	ResetPasswordToken string // Hashed password reset token.
	Enabled            bool

	IsAdmin bool `gorm:"not null;default:false" json:"is_admin"`

	// Define the relationship with roles
	Roles []Role `gorm:"many2many:user_roles;" json:"roles"`
}
