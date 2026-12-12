package models

import "gorm.io/gorm"

type User struct {
    gorm.Model
    Name  string `json:"name"`
    Email string `json:"email" gorm:"unique"`
    Age   int    `json:"age"`
	Isactive bool   `json:"is_active" gorm:"default:true"`
	Isadmin bool `json:"is_admin" gorm:"default:false"`

}