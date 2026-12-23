-- Migration: 000004_create_deck_requests.up.sql
-- Description: Create deck_requests table for Private Portfolio Deck lead submissions

CREATE TABLE IF NOT EXISTS deck_requests (
    id CHAR(26) NOT NULL,
    name VARCHAR(120) NOT NULL,
    email VARCHAR(255) NOT NULL,
    company VARCHAR(150) NOT NULL DEFAULT '',
    timeline VARCHAR(100) NOT NULL DEFAULT '',
    email_status ENUM('sent', 'failed') NOT NULL DEFAULT 'sent',
    ip_address VARCHAR(45) NULL,
    created_at DATETIME NOT NULL,
    PRIMARY KEY (id),
    INDEX idx_deck_requests_email (email),
    INDEX idx_deck_requests_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
