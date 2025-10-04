package dto

import "time"

// ProductRequest represents the request body for creating a product
type ProductRequest struct {
	Name          string  `json:"name" binding:"required"`
	Description   string  `json:"description" binding:"required"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	StockQuantity int     `json:"stockQuantity" binding:"required,gt=0"`
}

// ProductResponse represents the response for product operations
type ProductResponse struct {
	ID                  uint       `json:"id"`
	Name                string     `json:"name"`
	Description         string     `json:"description"`
	Price               float64    `json:"price"`
	StockQuantity       int        `json:"stockQuantity"`
	ExternalAPIResponse *string    `json:"externalApiResponse,omitempty"`
	LastUpdated         *time.Time `json:"lastUpdated,omitempty"`
	Message             *string    `json:"message,omitempty"`
}

// ExternalAPIResponse represents the response from JSONPlaceholder API
type ExternalAPIResponse struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

// ConnectionPoolInfo represents connection pool metrics
type ConnectionPoolInfo struct {
	PoolName          string `json:"poolName"`
	MaxOpenConns      int    `json:"maximumPoolSize"`
	OpenConns         int    `json:"totalConnections"`
	InUse             int    `json:"activeConnections"`
	Idle              int    `json:"idleConnections"`
	WaitCount         int64  `json:"waitCount"`
	WaitDuration      int64  `json:"waitDuration"` // in milliseconds
	MaxIdleClosed     int64  `json:"maxIdleClosed"`
	MaxLifetimeClosed int64  `json:"maxLifetimeClosed"`
	Status            string `json:"status"`
	Timestamp         int64  `json:"timestamp"`
}

// QuickStatus represents a simplified status check
type QuickStatus struct {
	Active  int   `json:"active"`
	Idle    int   `json:"idle"`
	Total   int   `json:"total"`
	Waiting int64 `json:"waiting"`
	Max     int   `json:"max"`
	Healthy bool  `json:"healthy"`
}

// PostmanEchoResponse represents the response from Postman Echo API
type PostmanEchoResponse struct {
	Delay int `json:"delay"`
}
