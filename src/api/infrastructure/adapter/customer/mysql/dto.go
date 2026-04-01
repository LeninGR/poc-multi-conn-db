package mysql

import (
	"database/sql"

	"poc-multi-conn-db/src/api/domain/entity"
)

// CustomerDTO represents the database row for customers table
type CustomerDTO struct {
	ID        string         `db:"customer_id"`
	Name      string         `db:"name"`
	Email     string         `db:"email"`
	Phone     sql.NullString `db:"phone"`
	CreatedAt sql.NullTime   `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
}

// ToCustomer maps CustomerDTO to entity.Customer
func (dto *CustomerDTO) ToCustomer() *entity.Customer {
	customer := &entity.Customer{
		ID:    dto.ID,
		Name:  dto.Name,
		Email: dto.Email,
	}

	if dto.Phone.Valid {
		customer.Phone = dto.Phone.String
	}

	if dto.CreatedAt.Valid {
		customer.CreatedAt = dto.CreatedAt.Time
	}

	if dto.UpdatedAt.Valid {
		customer.UpdatedAt = dto.UpdatedAt.Time
	}

	return customer
}
