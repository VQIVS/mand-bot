package product

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Title       string `gorm:"not null"`
	Price       int    `gorm:"not null"`
	Description string
	CategoryID  uint
	Category    *Category
	FilePath    string `gorm:"not null"`
	ImagePath   string `gorm:"not null"`
}

type Category struct {
	gorm.Model
	Name string `gorm:"not null"`
}
