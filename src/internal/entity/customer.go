package entity

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name      string         `gorm:"type:varchar(100);not null" validate:"required,min=2,max=100"`
	Email     string         `gorm:"type:varchar(255);uniqueIndex;not null" validate:"required,email"`
	Phone     string         `gorm:"type:varchar(15);not null" validate:"required,min=10,max=15"`
	Password  string         `gorm:"type:varchar(255);not null" validate:"required,min=6"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"` // Soft delete

	// Relations
	Addresses []Address `gorm:"foreignKey:CustomerID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
