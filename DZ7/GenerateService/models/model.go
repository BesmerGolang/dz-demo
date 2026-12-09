package models

import (
	"time"

	"gorm.io/gorm"
)

type Code struct {
	gorm.Model
	PhoneNumber string    `gorm:"index;not null"`
	Code        string    `gorm:"not null"`
	ExpiresAt   time.Time `gorm:"not null"`
	Attempts    int       `gorm:"default:0"`
	SessionID   string    `gorm:"uniqueIndex;not null"`
}
