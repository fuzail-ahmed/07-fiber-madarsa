package model

import (
	"time"

	"gorm.io/gorm"
)

// Testimonials struct
type Testimonials struct {
	gorm.Model
	Img           string `gorm:"not null" json:"img"`
	ImgAlt        string `gorm:"not null" json:"img_alt"`
	ImgAltUr      string `gorm:"not null" json:"img_alt_ur"`
	Name          string `gorm:"not null" json:"name"`
	NameUr        string `gorm:"not null" json:"name_ur"`
	Designation   string `gorm:"not null" json:"designation"`
	DesignationUr string `gorm:"not null" json:"designation_ur"`
	Comment       string `gorm:"not null" json:"comment"`
	CommentUr     string `gorm:"not null" json:"comment_ur"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type TestimonialsLang struct {
	ID          uint   `json:"id"`
	Img         string `json:"img"`
	ImgAlt      string `json:"img_alt"`
	Name        string `json:"name"`
	Designation string `json:"designation"`
	Comment     string `json:"comment"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
