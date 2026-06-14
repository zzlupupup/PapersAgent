package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Email    string `json:"email" gorm:"uniqueIndex;size:128;not null"`
	Password string `json:"-" gorm:"size:256;not null"`
	Role     string `json:"role" gorm:"size:16;default:user"`
}

func (User) TableName() string {
	return "users"
}
