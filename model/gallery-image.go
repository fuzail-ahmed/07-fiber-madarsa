package model

import (
	"time"

	"gorm.io/gorm"
)

// GalleryImage struct
type GalleryImage struct {
	gorm.Model
	Img              string `gorm:"not null" json:"img"`
	ImgAlt           string `gorm:"not null" json:"img_alt"`
	ImgAltUr         string `gorm:"not null" json:"img_alt_ur"`
	GalleryHeadingID uint   `gorm:"not null" json:"gallery_heading_id"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
