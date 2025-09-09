package model

import (
	"time"

	"gorm.io/gorm"
)

// EventImage struct
type EventImage struct {
	gorm.Model
	Img      string `gorm:"not null" json:"img"`
	ImgAlt   string `gorm:"not null" json:"img_alt"`
	ImgAltUr string `gorm:"not null" json:"img_alt_ur"`
	EventID  string `gorm:"not null" json:"event_id"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
