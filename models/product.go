package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID                  uint           `gorm:"primaryKey" json:"id"`
	Name                string         `gorm:"not null" json:"name"`
	Description         string         `gorm:"not null" json:"description"`
	Price               float64        `gorm:"not null" json:"price"`
	StockQuantity       int            `gorm:"column:stock_quantity;not null" json:"stockQuantity"`
	ExternalAPIResponse *string        `gorm:"column:external_api_response" json:"externalApiResponse,omitempty"`
	LastUpdated         *time.Time     `gorm:"column:last_updated" json:"lastUpdated,omitempty"`
	CreatedAt           time.Time      `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt           time.Time      `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"-"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Product) TableName() string {
	return "products"
}

// BeforeCreate hook
func (p *Product) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	p.CreatedAt = now
	p.LastUpdated = &now
	return nil
}

// BeforeUpdate hook
func (p *Product) BeforeUpdate(tx *gorm.DB) error {
	now := time.Now()
	p.LastUpdated = &now
	return nil
}
