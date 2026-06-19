CREATE DATABASE IF NOT EXISTS tenticket CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE tenticket;

CREATE TABLE IF NOT EXISTS counters (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) DEFAULT 'Ticket Collection',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    plain_password VARCHAR(50) DEFAULT NULL,
    role ENUM('admin', 'cashier') NOT NULL DEFAULT 'cashier',
    status ENUM('active', 'deactivated') NOT NULL DEFAULT 'active',
    counter_id INT DEFAULT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (counter_id) REFERENCES counters(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS customers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    mobile_number VARCHAR(15) NOT NULL,
    dob DATE DEFAULT NULL,
    address TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_customers_mobile (mobile_number)
);

CREATE TABLE IF NOT EXISTS tickets (
    id INT AUTO_INCREMENT PRIMARY KEY,
    customer_id INT DEFAULT NULL,
    customer_name VARCHAR(100) NOT NULL,
    mobile_number VARCHAR(15) NOT NULL,
    address TEXT,
    visit_date DATE NOT NULL,
    ticket_type ENUM('full_park', 'activities_10') NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    unit_price DECIMAL(10, 2) NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL,
    payment_method ENUM('cash', 'upi', 'card') NOT NULL DEFAULT 'cash',
    band_color ENUM('red', 'blue', 'none') NOT NULL DEFAULT 'none',
    cashier_id INT NOT NULL,
    counter_id INT DEFAULT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE SET NULL,
    FOREIGN KEY (cashier_id) REFERENCES users(id),
    FOREIGN KEY (counter_id) REFERENCES counters(id) ON DELETE SET NULL,
    INDEX idx_tickets_created_at (created_at),
    INDEX idx_tickets_visit_date (visit_date),
    INDEX idx_tickets_ticket_type (ticket_type),
    INDEX idx_tickets_payment_method (payment_method)
);

-- Seed counters
INSERT INTO counters (name, description) VALUES
    ('Counter 1', 'Ticket Collection'),
    ('Counter 2', 'Ticket Collection'),
    ('Counter 3', 'Ticket Collection'),
    ('Counter 4', 'Ticket Collection')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- Default admin: username=admin, password=Admin@123
-- Default cashier: username=atharva, password=Cashier@123
-- Passwords are set by the Go seed on first run.
