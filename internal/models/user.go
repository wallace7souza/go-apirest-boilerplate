package models

import "time"

type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleUser  Role = "USER"
)

type User struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Email          string    `json:"email" gorm:"unique;not null"`
	Username       string    `json:"username" gorm:"unique;not null"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	Salt           string    `json:"salt"`
	HashedPassword string    `json:"hashedPassword"`
	PhoneNumber    string    `json:"phoneNumber" gorm:"size:20"`
	Role           Role      `json:"role" gorm:"type:ENUM('ADMIN', 'USER');default:'USER'"`
	Enable         bool      `json:"enable" gorm:"default:true"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
