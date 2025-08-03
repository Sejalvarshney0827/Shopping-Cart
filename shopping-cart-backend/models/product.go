package models

import "gorm.io/gorm"

var DB *gorm.DB

type Product struct {
	gorm.Model
	Name        string  `json:"name" gorm:"not null"`
	Description string  `json:"description"`
	Price       float64 `json:"price" gorm:"not null"`
	Quantity    int     `json:"quantity"`
}
