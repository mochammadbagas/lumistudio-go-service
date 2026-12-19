-- Migration: 000002_create_landing_sections.up.sql
-- Description: Create landing_sections table for Landing Page CMS singleton sections

CREATE TABLE IF NOT EXISTS landing_sections (
    id CHAR(26) NOT NULL,
    section_key VARCHAR(64) NOT NULL,
    section_value JSON NOT NULL,
    updated_by CHAR(26) NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_landing_sections_key (section_key),
    CONSTRAINT fk_landing_sections_updated_by FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
