package models

import (
	"database/sql"
	"fmt"
)

// BankService represents a bank service
type BankService struct {
	ServiceID   string          `json:"service_id" db:"serviceid"`
	Name        string          `json:"name" db:"name"`
	Description sql.NullString  `json:"description" db:"description"`
	Fee         sql.NullFloat64 `json:"fee" db:"fee"`
}

// BankServiceRepository defines the interface for bank service operations
type BankServiceRepository interface {
	// Basic CRUD operations
	GetAll() ([]BankService, error)
	GetByID(serviceID string) (*BankService, error)
	Create(service *BankService) error
	Update(service *BankService) error
	Delete(serviceID string) error

	// Additional operations
	CheckServiceExists(serviceID string) (bool, error)
	GetServiceCount() (int, error)
}

// bankServiceRepository implements BankServiceRepository
type bankServiceRepository struct {
	db *sql.DB
}

// NewBankServiceRepository creates a new bank service repository
func NewBankServiceRepository(db *sql.DB) BankServiceRepository {
	return &bankServiceRepository{db: db}
}

// GetAll retrieves all bank services
func (r *bankServiceRepository) GetAll() ([]BankService, error) {
	query := `
		SELECT serviceid, name, description, fee
		FROM bankservice 
		ORDER BY name ASC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query bank services: %w", err)
	}
	defer rows.Close()

	var services []BankService
	for rows.Next() {
		var service BankService
		err := rows.Scan(
			&service.ServiceID,
			&service.Name,
			&service.Description,
			&service.Fee,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bank service: %w", err)
		}
		services = append(services, service)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bank service rows: %w", err)
	}

	return services, nil
}

// GetByID retrieves a bank service by ID
func (r *bankServiceRepository) GetByID(serviceID string) (*BankService, error) {
	query := `
		SELECT serviceid, name, description, fee
		FROM bankservice 
		WHERE serviceid = $1
	`

	var service BankService
	err := r.db.QueryRow(query, serviceID).Scan(
		&service.ServiceID,
		&service.Name,
		&service.Description,
		&service.Fee,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("bank service with ID %s not found", serviceID)
		}
		return nil, fmt.Errorf("failed to get bank service: %w", err)
	}

	return &service, nil
}

// Create creates a new bank service
func (r *bankServiceRepository) Create(service *BankService) error {
	query := `
		INSERT INTO bankservice (serviceid, name, description, fee)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.Exec(query,
		service.ServiceID,
		service.Name,
		service.Description,
		service.Fee,
	)

	if err != nil {
		return fmt.Errorf("failed to create bank service: %w", err)
	}

	return nil
}

// Update updates an existing bank service
func (r *bankServiceRepository) Update(service *BankService) error {
	query := `
		UPDATE bankservice 
		SET name = $2, description = $3, fee = $4
		WHERE serviceid = $1
	`

	result, err := r.db.Exec(query,
		service.ServiceID,
		service.Name,
		service.Description,
		service.Fee,
	)

	if err != nil {
		return fmt.Errorf("failed to update bank service: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("bank service with ID %s not found", service.ServiceID)
	}

	return nil
}

// Delete deletes a bank service
func (r *bankServiceRepository) Delete(serviceID string) error {
	query := `DELETE FROM bankservice WHERE serviceid = $1`

	result, err := r.db.Exec(query, serviceID)
	if err != nil {
		return fmt.Errorf("failed to delete bank service: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("bank service with ID %s not found", serviceID)
	}

	return nil
}

// CheckServiceExists checks if a service exists
func (r *bankServiceRepository) CheckServiceExists(serviceID string) (bool, error) {
	query := `SELECT COUNT(*) FROM bankservice WHERE serviceid = $1`

	var count int
	err := r.db.QueryRow(query, serviceID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check service existence: %w", err)
	}

	return count > 0, nil
}

// GetServiceCount returns the total number of services
func (r *bankServiceRepository) GetServiceCount() (int, error) {
	query := `SELECT COUNT(*) FROM bankservice`

	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get service count: %w", err)
	}

	return count, nil
}
