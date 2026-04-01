-- Database: purchase_db
-- Version: MySQL 5.7
-- Purpose: Store purchase history for customers

CREATE DATABASE IF NOT EXISTS purchase_db;
USE purchase_db;

CREATE TABLE IF NOT EXISTS purchases (
    id INT PRIMARY KEY AUTO_INCREMENT,
    purchase_id VARCHAR(36) UNIQUE NOT NULL,  -- UUID format
    customer_id VARCHAR(36) NOT NULL,         -- FK to customers.customer_id
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    status ENUM('pending', 'completed', 'cancelled', 'refunded') DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_customer_id (customer_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Sample data for customer 550e8400-e29b-41d4-a716-446655440001
INSERT INTO purchases (purchase_id, customer_id, amount, currency, status) VALUES
    ('f47ac10b-58cc-4372-a567-0e02b2c3d001', '550e8400-e29b-41d4-a716-446655440001', 150.99, 'USD', 'completed'),
    ('f47ac10b-58cc-4372-a567-0e02b2c3d002', '550e8400-e29b-41d4-a716-446655440001', 89.50, 'USD', 'completed'),
    ('f47ac10b-58cc-4372-a567-0e02b2c3d003', '550e8400-e29b-41d4-a716-446655440001', 299.00, 'EUR', 'pending');

-- Sample data for customer 550e8400-e29b-41d4-a716-446655440002
INSERT INTO purchases (purchase_id, customer_id, amount, currency, status) VALUES
    ('f47ac10b-58cc-4372-a567-0e02b2c3d004', '550e8400-e29b-41d4-a716-446655440002', 45.00, 'USD', 'completed'),
    ('f47ac10b-58cc-4372-a567-0e02b2c3d005', '550e8400-e29b-41d4-a716-446655440002', 120.00, 'USD', 'cancelled');
