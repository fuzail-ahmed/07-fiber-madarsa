package model

import (
	"time"

	"gorm.io/gorm"
)

// GalleryHeading struct
type GalleryHeading struct {
	gorm.Model
	Heading   string `gorm:"not null" json:"heading"`
	HeadingUr string `gorm:"not null" json:"heading_ur"`

	GalleryImages []GalleryImage `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"gallery_images"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
