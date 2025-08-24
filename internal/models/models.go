package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FirstName string `json:"firstname" gorm:"size:100;not null"`
	LastName  string `json:"lastname" gorm:"size:100;not null"`
	Email     string `json:"email" gorm:"size:255;uniqueIndex;not null"`
}

type Restaurant struct {
	gorm.Model
	Name         string    `json:"name" gorm:"size:100;not null"`
	FoodCategory string    `json:"category" gorm:"size:200"`
	Products     []Product `gorm:"foreignKey:RestaurantID"`
}

type Product struct {
	gorm.Model
	Name         string `json:"name" gorm:"size:100;not null"`
	Price        uint   `json:"price" gorm:"not null"`
	RestaurantID uint   `json:"res_id" gorm:"not null"`
}

