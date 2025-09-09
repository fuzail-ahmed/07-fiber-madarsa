package model

import (
	"gorm.io/gorm"
)

// Personnel struct
type Personnel struct {
	gorm.Model

	Name           string  `gorm:"not null" json:"name"`
	Status         string  `gorm:"not null" json:"status"`
	Role           string  `gorm:"not null" json:"role"`
	PersonnelImage *string `json:"personnel_image,omitempty"`
	Subjects       *string `json:"subjects,omitempty"`
	DateOfBirth    *string `json:"dob"`
	DateOfPassing  *string `json:"dop"`
	History        *string `json:"history"`
	Notes          *string `json:"notes,omitempty"`

	NameUr          string  `gorm:"not null" json:"name_ur"`
	RoleUr          string  `gorm:"not null" json:"role_ur"`
	SubjectsUr      *string `json:"subjects_ur,omitempty"`
	DateOfBirthUr   *string `json:"dob_ur"`
	DateOfPassingUr *string `json:"dop_ur"`
	HistoryUr       *string `json:"history_ur"`
	NotesUr         *string `json:"notes_ur,omitempty"`
}
