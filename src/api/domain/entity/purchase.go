package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// PurchaseStatus represents the status of a purchase
type PurchaseStatus string

const (
	StatusPending   PurchaseStatus = "pending"
	StatusCompleted PurchaseStatus = "completed"
	StatusCancelled PurchaseStatus = "cancelled"
	StatusRefunded  PurchaseStatus = "refunded"
)

// Purchase represents a customer purchase stored in DB2 (MySQL 5.7)
type Purchase struct {
	ID         string          // purchase_id (UUID format)
	CustomerID string          // Reference to Customer.ID
	Amount     decimal.Decimal // Using shopspring/decimal for precision
	Currency   string
	Status     PurchaseStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// PurchaseResponse is the JSON representation for API responses
type PurchaseResponse struct {
	ID         string `json:"id"`
	CustomerID string `json:"customer_id"`
	Amount     string `json:"amount"`
	Currency   string `json:"currency"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// ToResponse converts Purchase entity to PurchaseResponse DTO
func (p *Purchase) ToResponse() *PurchaseResponse {
	return &PurchaseResponse{
		ID:         p.ID,
		CustomerID: p.CustomerID,
		Amount:     p.Amount.String(),
		Currency:   p.Currency,
		Status:     string(p.Status),
		CreatedAt:  p.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  p.UpdatedAt.Format(time.RFC3339),
	}
}
