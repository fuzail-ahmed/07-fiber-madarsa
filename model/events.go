package model

import (
	"time"

	"gorm.io/gorm"
)

// Event struct
type Event struct {
	gorm.Model
	Title         string `gorm:"not null" json:"title"`
	Date          string `gorm:"not null" json:"date"`
	EventOwner    string `gorm:"not null" json:"event_owner"`
	Description   string `gorm:"not null" json:"description"`
	Address       string `gorm:"not null" json:"address"`
	TitleUr       string `gorm:"not null" json:"title_ur"`
	DateUr        string `gorm:"not null" json:"date_ur"`
	EventOwnerUr  string `gorm:"not null" json:"event_owner_ur"`
	DescriptionUr string `gorm:"not null" json:"description_ur"`
	AddressUr     string `gorm:"not null" json:"address_ur"`
	EventPic      string `gorm:"null" json:"event_pic"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type EventLang struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Date        string `json:"date"`
	EventOwner  string `json:"event_owner"`
	Description string `json:"description"`
	Address     string `json:"address"`
	EventPic    string `json:"event_pic"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
