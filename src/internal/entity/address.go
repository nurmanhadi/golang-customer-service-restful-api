package entity

import (
	"time"

	"gorm.io/gorm"
)

type Address struct {
	ID         string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CustomerID string         `gorm:"type:uuid;not null" validate:"required"`
	Label      string         `gorm:"type:varchar(50);not null" validate:"required,max=50"`
	Street     string         `gorm:"type:text;not null" validate:"required,max=255"`
	City       string         `gorm:"type:varchar(100);not null" validate:"required,max=100"`
	Province   string         `gorm:"type:varchar(100);not null" validate:"required,max=100"`
	PostalCode string         `gorm:"type:varchar(10);not null" validate:"required,max=10"`
	IsDefault  bool           `gorm:"default:false"`
	CreatedAt  time.Time      `gorm:"autoCreateTime"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime"`
	DeletedAt  gorm.DeletedAt `gorm:"index"` // Soft delete

	// Relations
	Customer Customer `json:"-" gorm:"foreignKey:CustomerID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
