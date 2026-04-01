package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ConfigMap holds database configurations by name
type ConfigMap map[string]DatabaseConfig

// DatabaseConfig holds individual database connection settings
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	Driver          string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// GetDSN builds the Data Source Name for MySQL connection
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=UTC",
		c.User, c.Password, c.Host, c.Port, c.Name)
}

// ConnectionFactory creates and manages database connections
type ConnectionFactory struct {
	registry *DriverRegistry
}

// NewConnectionFactory creates a new connection factory with registered drivers
func NewConnectionFactory() *ConnectionFactory {
	registry := NewDriverRegistry()
	registry.Register(NewMySQL80Driver())
	registry.Register(NewMySQL57Driver())

	return &ConnectionFactory{
		registry: registry,
	}
}

// CreateConnection establishes a new database connection using the specified driver
func (f *ConnectionFactory) CreateConnection(ctx context.Context, cfg DatabaseConfig) (*sql.DB, error) {
	dbDriver, ok := f.registry.Get(cfg.Driver)
	if !ok {
		return nil, fmt.Errorf("unsupported driver: %s (available: %v)", cfg.Driver, f.registry.AvailableDrivers())
	}

	db, err := dbDriver.Open(cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open connection with driver %s: %w", cfg.Driver, err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verify connection with context
	if err := f.pingWithContext(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("connection verification failed: %w", err)
	}

	return db, nil
}

// pingWithContext performs a ping with timeout
func (f *ConnectionFactory) pingWithContext(ctx context.Context, db *sql.DB) error {
	type result struct {
		err error
	}

	resultCh := make(chan result, 1)
	go func() {
		resultCh <- result{err: db.Ping()}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case r := <-resultCh:
		return r.err
	case <-time.After(5 * time.Second):
		return fmt.Errorf("ping timeout after 5 seconds")
	}
}

// GetDriverInfo returns information about a registered driver
func (f *ConnectionFactory) GetDriverInfo(driverName string) (string, bool) {
	dbDriver, ok := f.registry.Get(driverName)
	if !ok {
		return "", false
	}

	features := make([]string, 0)
	for _, feat := range []Feature{
		FeatureWindowFunctions,
		FeatureCTE,
		FeatureJSONTable,
	} {
		if dbDriver.SupportsFeature(feat) {
			features = append(features, string(feat))
		}
	}

	return fmt.Sprintf("Driver: %s, Features: %v", dbDriver.Name(), features), true
}
