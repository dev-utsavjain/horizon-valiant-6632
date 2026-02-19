package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"type:varchar(255);unique;not null" json:"email"`
	Name     string `gorm:"type:varchar(255);not null" json:"name"`
	Password string `gorm:"type:varchar(255);not null" json:"-"`
	Role     string `gorm:"type:varchar(50);not null;default:sales_rep" json:"role"`
}

func (User) TableName() string {
	return "users"
}