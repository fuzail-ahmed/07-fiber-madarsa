package model

import "gorm.io/gorm"

type Migration struct {
	gorm.Model
	Version string `gorm:"unique"`
}
