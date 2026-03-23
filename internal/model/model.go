package model

import (
	"time"
)

type User struct {
	ID        uint   `gorm:"primarykey"`
	Email     string `gorm:"size:128;uniqueIndex;not null"`
	Name      string `gorm:"size:64;not null"`
	Password  string `gorm:"size:255;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Product struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:128;not null"`
	SKU       string `gorm:"size:32;uniqueIndex;not null"`
	Price     int64  `gorm:"not null"`
	Stock     int    `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Order struct {
	ID          uint `gorm:"primaryKey"`
	OrderNo     string
	UserID      uint       `gorm:"index;not null"`
	TotalAmount int64      `gorm:"not null"`
	Status      string     `gorm:"size:16;index;not null"`
	PaidAt      *time.Time `gorm:"index"`
	Items       []OrderItem
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type OrderItem struct {
	ID        uint `gorm:"primaryKey"`
	OrderID   uint `gorm:"index;not null"`
	ProductID uint `gorm:"index;not null"`
	Product   Product
	Quantity  int   `gorm:"not null"`
	UnitPrice int64 `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
