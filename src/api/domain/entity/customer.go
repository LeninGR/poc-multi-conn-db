package entity

import "time"

// Customer represents basic customer information stored in DB1 (MySQL 8.0)
type Customer struct {
	ID        string
	Name      string
	Email     string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CustomerResult represents the combined result of customer + purchases
type CustomerResult struct {
	Customer  *Customer
	Purchases []*Purchase
	Warning   string
}
