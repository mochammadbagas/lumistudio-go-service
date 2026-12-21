-- Migration: 000003_create_projects.up.sql
-- Description: Create projects table for Portfolio / Case Studies CMS

CREATE TABLE IF NOT EXISTS projects (
    id CHAR(26) NOT NULL,
    slug VARCHAR(150) NOT NULL,
    name VARCHAR(180) NOT NULL,
    tagline VARCHAR(300) NOT NULL,
    category VARCHAR(150) NOT NULL,
    year VARCHAR(10) NOT NULL,
    summary TEXT NOT NULL,
    challenge TEXT NOT NULL,
    solution TEXT NOT NULL,
    deliverables JSON NOT NULL,
    metrics JSON NOT NULL,
    banner_media_id CHAR(26) NULL,
    mobile_banner_media_id CHAR(26) NULL,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    status ENUM('draft', 'published', 'archived') NOT NULL DEFAULT 'draft',
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_projects_slug (slug),
    INDEX idx_projects_status_deleted_featured_sort (status, deleted_at, is_featured, sort_order),
    CONSTRAINT fk_projects_banner_media FOREIGN KEY (banner_media_id) REFERENCES media(id) ON DELETE SET NULL,
    CONSTRAINT fk_projects_mobile_banner_media FOREIGN KEY (mobile_banner_media_id) REFERENCES media(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
