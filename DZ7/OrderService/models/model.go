package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	PhoneNumber string `gorm:"index;not null"`
	ProductID   int64  `gorm:"not null"`
	Quantity    int    `gorm:"not null"`
	Status      string `gorm:"not null"`
}
