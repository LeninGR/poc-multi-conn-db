package database

import (
	"database/sql"
	"fmt"
)

// DriverRegistry manages database driver implementations
type DriverRegistry struct {
	drivers map[string]DatabaseDriver
}

// NewDriverRegistry creates a new driver registry
func NewDriverRegistry() *DriverRegistry {
	return &DriverRegistry{
		drivers: make(map[string]DatabaseDriver),
	}
}

// Register adds a driver to the registry
func (r *DriverRegistry) Register(driver DatabaseDriver) {
	r.drivers[driver.Name()] = driver
}

// Get retrieves a driver by name
func (r *DriverRegistry) Get(name string) (DatabaseDriver, bool) {
	driver, ok := r.drivers[name]
	return driver, ok
}

// AvailableDrivers returns a list of all registered driver names
func (r *DriverRegistry) AvailableDrivers() []string {
	names := make([]string, 0, len(r.drivers))
	for name := range r.drivers {
		names = append(names, name)
	}
	return names
}

// DatabaseDriver interface for database-specific drivers
type DatabaseDriver interface {
	Name() string
	Open(dsn string) (*sql.DB, error)
	SupportsFeature(feature Feature) bool
}

// Feature represents MySQL feature flags
type Feature string

const (
	FeatureWindowFunctions Feature = "window_functions"
	FeatureCTE             Feature = "cte"
	FeatureJSONTable       Feature = "json_table"
)

// MySQL80Driver implements DatabaseDriver for MySQL 8.0
type MySQL80Driver struct{}

// NewMySQL80Driver creates a MySQL 8.0 driver
func NewMySQL80Driver() *MySQL80Driver {
	return &MySQL80Driver{}
}

// Name returns the driver name
func (d *MySQL80Driver) Name() string {
	return "mysql80"
}

// Open opens a database connection
func (d *MySQL80Driver) Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open MySQL 8.0 connection: %w", err)
	}
	return db, nil
}

// SupportsFeature checks if the driver supports a feature
func (d *MySQL80Driver) SupportsFeature(feature Feature) bool {
	switch feature {
	case FeatureWindowFunctions, FeatureCTE, FeatureJSONTable:
		return true
	default:
		return false
	}
}

// MySQL57Driver implements DatabaseDriver for MySQL 5.7
type MySQL57Driver struct{}

// NewMySQL57Driver creates a MySQL 5.7 driver
func NewMySQL57Driver() *MySQL57Driver {
	return &MySQL57Driver{}
}

// Name returns the driver name
func (d *MySQL57Driver) Name() string {
	return "mysql57"
}

// Open opens a database connection
func (d *MySQL57Driver) Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open MySQL 5.7 connection: %w", err)
	}
	return db, nil
}

// SupportsFeature checks if the driver supports a feature
func (d *MySQL57Driver) SupportsFeature(feature Feature) bool {
	// MySQL 5.7 doesn't support window functions, CTEs, or JSON_TABLE
	return false
}
