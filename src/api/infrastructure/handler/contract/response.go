package contract

import (
	"time"

	"poc-multi-conn-db/src/api/domain/entity"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// CustomerWithPurchasesResponse represents the response for customer with purchases
type CustomerWithPurchasesResponse struct {
	Customer  *CustomerDTO   `json:"customer"`
	Purchases []*PurchaseDTO `json:"purchases"`
}

// CustomerDTO represents customer data in response
type CustomerDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// PurchaseDTO represents purchase data in response
type PurchaseDTO struct {
	ID         string `json:"id"`
	CustomerID string `json:"customer_id"`
	Amount     string `json:"amount"`
	Currency   string `json:"currency"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// ToCustomerDTO converts entity to CustomerDTO
func ToCustomerDTO(c *entity.Customer) *CustomerDTO {
	if c == nil {
		return nil
	}
	return &CustomerDTO{
		ID:        c.ID,
		Name:      c.Name,
		Email:     c.Email,
		Phone:     c.Phone,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
		UpdatedAt: c.UpdatedAt.Format(time.RFC3339),
	}
}

// ToPurchaseDTOs converts entities to PurchaseDTOs
func ToPurchaseDTOs(purchases []*entity.Purchase) []*PurchaseDTO {
	if purchases == nil {
		return []*PurchaseDTO{}
	}
	dtos := make([]*PurchaseDTO, len(purchases))
	for i, p := range purchases {
		dtos[i] = &PurchaseDTO{
			ID:         p.ID,
			CustomerID: p.CustomerID,
			Amount:     p.Amount.String(),
			Currency:   p.Currency,
			Status:     string(p.Status),
			CreatedAt:  p.CreatedAt.Format(time.RFC3339),
			UpdatedAt:  p.UpdatedAt.Format(time.RFC3339),
		}
	}
	return dtos
}
