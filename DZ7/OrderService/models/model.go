package models

import "gorm.io/gorm"

type User struct {
	ID          uint   `gorm:"primaryKey"`
	PhoneNumber string `gorm:"uniqueIndex;not null"`
}

type Order struct {
	gorm.Model
	UserID uint `gorm:"index;not null"`
	User   User
	Status string `gorm:"not null"`
	Items  []OrderItem
}

type Product struct {
	ID int64 `gorm:"primaryKey;autoIncrement:false;check:id > 0"`
}

type OrderItem struct {
	ID        uint  `gorm:"primaryKey"`
	OrderID   uint  `gorm:"not null;uniqueIndex:idx_order_product"`
	ProductID int64 `gorm:"not null;uniqueIndex:idx_order_product"`
	Product   Product
	Quantity  int `gorm:"not null;check:quantity > 0"`
}
