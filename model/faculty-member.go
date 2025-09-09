package model

import (
	"time"

	"gorm.io/gorm"
)

// FacultyMember struct
type FacultyMember struct {
	gorm.Model
	Name               string `gorm:"not null" json:"name"`
	NameUr             string `gorm:"not null" json:"name_ur"`
	ProfilePic         string `gorm:"null" json:"profile_pic"`
	Speciality         string `gorm:"not null" json:"speciality"`
	SpecialityUr       string `gorm:"not null" json:"speciality_ur"`
	Subject1           string `gorm:"not null" json:"subject1"`
	Subject1Ur         string `gorm:"not null" json:"subject1_ur"`
	Subject1Percentage string `gorm:"not null" json:"subject1_percentage"`
	Subject2           string `gorm:"not null" json:"subject2"`
	Subject2Ur         string `gorm:"not null" json:"subject2_ur"`
	Subject2Percentage string `gorm:"not null" json:"subject2_percentage"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type FacultyMemberLang struct {
	ID                 uint   `json:"id"`
	Name               string `json:"name"`
	ProfilePic         string `json:"profile_pic"`
	Speciality         string `json:"speciality"`
	Subject1           string `json:"subject1"`
	Subject1Percentage string `json:"subject1_percentage"`
	Subject2           string `json:"subject2"`
	Subject2Percentage string `json:"subject2_percentage"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
