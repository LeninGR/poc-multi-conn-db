package mysql

import (
	"context"
	"database/sql"
	"errors"

	"poc-multi-conn-db/src/api/domain/entity"
	apperrors "poc-multi-conn-db/src/api/domain/err"
	"poc-multi-conn-db/src/api/domain/port"
)

// CustomerAdapter implements the CustomerRepository port using MySQL
type CustomerAdapter struct {
	db *sql.DB
}

// Ensure CustomerAdapter implements the interface at compile time
var _ port.CustomerRepository = (*CustomerAdapter)(nil)

// NewCustomerAdapter creates a new CustomerAdapter with the given database connection
func NewCustomerAdapter(db *sql.DB) *CustomerAdapter {
	return &CustomerAdapter{db: db}
}

// FindByID retrieves a customer by their customer_id
func (a *CustomerAdapter) FindByID(ctx context.Context, customerID string) (*entity.Customer, error) {
	if customerID == "" {
		return nil, apperrors.ErrInvalidCustomerID
	}

	query := `SELECT customer_id, name, email, phone, created_at, updated_at 
			  FROM customers 
			  WHERE customer_id = ?`

	var d CustomerDTO
	err := a.db.QueryRowContext(ctx, query, customerID).Scan(
		&d.ID,
		&d.Name,
		&d.Email,
		&d.Phone,
		&d.CreatedAt,
		&d.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrCustomerNotFound
		}
		return nil, apperrors.ErrCustomerDatabaseUnavailable
	}

	return d.ToCustomer(), nil
}

// FindAll retrieves all customers with pagination
func (a *CustomerAdapter) FindAll(ctx context.Context, limit, offset int) ([]*entity.Customer, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	query := `SELECT customer_id, name, email, phone, created_at, updated_at 
			  FROM customers 
			  ORDER BY created_at DESC
			  LIMIT ? OFFSET ?`

	rows, err := a.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, apperrors.ErrCustomerDatabaseUnavailable
	}
	defer rows.Close()

	var customers []*entity.Customer
	for rows.Next() {
		var d CustomerDTO
		if err := rows.Scan(
			&d.ID,
			&d.Name,
			&d.Email,
			&d.Phone,
			&d.CreatedAt,
			&d.UpdatedAt,
		); err != nil {
			return nil, apperrors.ErrCustomerDatabaseUnavailable
		}
		customers = append(customers, d.ToCustomer())
	}

	if err := rows.Err(); err != nil {
		return nil, apperrors.ErrCustomerDatabaseUnavailable
	}

	return customers, nil
}
