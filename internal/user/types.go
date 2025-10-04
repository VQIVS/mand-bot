package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FistName string `gorm:"not null"`
	LastName string `gorm:"not null"`
	Phone    string `gorm:"not null"`
	Age      int    `gorm:"not null"`
	Grade    string `gorm:"not null"` // A, B, C, D, E
}
