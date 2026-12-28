# Database Data Dictionary & Entity Relationships

**Document Type:** Technical Reference & Entity Relationship Guide
**Target Audience:** System Architects, Database Administrators, and Engineers
**Database Engine:** MySQL 8.0+ (InnoDB, UTF-8 Unicode `utf8mb4_0900_ai_ci`)

---

## 1. Entity Relationship Overview

```mermaid
erDiagram
    users ||--o| user_profiles : "has profile"
    users ||--o{ refresh_tokens : "owns sessions"
    users ||--o{ auth_tokens : "receives actions"
    users ||--o{ user_roles : "assigned"
    roles ||--o{ user_roles : "bound to"
    roles ||--o{ role_permissions : "granted"
    permissions ||--o{ role_permissions : "mapped"

    users ||--o{ articles : "authors"
    users ||--o{ media : "uploads"
    article_categories ||--o{ articles : "categorizes"
    media ||--o{ articles : "featured image"

    articles ||--o{ article_tag_pivots : "tagged"
    article_tags ||--o{ article_tag_pivots : "associated"
    articles ||--o{ article_media : "embeds"
    media ||--o{ article_media : "referenced"
    articles ||--o{ article_revisions : "tracks history"
    articles ||--o{ article_analytics_events : "generates events"
    articles ||--o{ article_daily_analytics : "aggregated metrics"
    users ||--o{ landing_sections : "updates"
```

---

## 2. Table Specifications

### 2.1 Identity, Profiles, & Sessions

#### `users`

Core user credentials and lifecycle status.

- `id`: `CHAR(26)` PK (ULID).
- `username`: `VARCHAR(50)` NOT NULL, UNIQUE.
- `email`: `VARCHAR(255)` NOT NULL, UNIQUE.
- `password_hash`: `VARCHAR(255)` NOT NULL (Argon2id hash string).
- `role`: `ENUM('super_admin', 'admin', 'user')` NOT NULL DEFAULT `'user'`.
- `status`: `ENUM('active', 'inactive', 'pending_verification', 'suspended')` NOT NULL DEFAULT `'active'`.
- `email_verified_at`: `DATETIME` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `user_profiles`

Extended profile information for a user.

- `user_id`: `CHAR(26)` PK / FK references `users(id)` ON DELETE CASCADE.
- `full_name`: `VARCHAR(100)` NOT NULL DEFAULT `''`.
- `bio`: `TEXT` NULL.
- `phone_number`: `VARCHAR(20)` NULL.
- `avatar_url`: `VARCHAR(500)` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `refresh_tokens`

Stateful session tracking supporting Refresh Token Rotation (RTR).

- `id`: `CHAR(26)` PK (ULID).
- `user_id`: `CHAR(26)` FK references `users(id)` ON DELETE CASCADE.
- `token_hash`: `VARCHAR(64)` NOT NULL UNIQUE (SHA-256 of raw refresh token).
- `token_family`: `VARCHAR(64)` NOT NULL (Lineage tracking ID).
- `is_revoked`: `BOOLEAN` NOT NULL DEFAULT `FALSE`.
- `expires_at`: `DATETIME` NOT NULL.
- `created_at`: `DATETIME` NOT NULL.
- `user_agent`: `VARCHAR(255)` NULL.
- `ip_address`: `VARCHAR(45)` NULL.

#### `auth_tokens`

One-time cryptographic tokens for email verification and password reset.

- `id`: `CHAR(26)` PK (ULID).
- `user_id`: `CHAR(26)` FK references `users(id)` ON DELETE CASCADE.
- `token_hash`: `VARCHAR(64)` NOT NULL UNIQUE (SHA-256 of raw action token).
- `token_type`: `ENUM('email_verification', 'password_reset', 'email_change')` NOT NULL.
- `payload`: `VARCHAR(255)` NULL (stores pending email during email changes).
- `is_used`: `BOOLEAN` NOT NULL DEFAULT `FALSE`.
- `expires_at`: `DATETIME` NOT NULL.
- `created_at`: `DATETIME` NOT NULL.

---

### 2.2 Granular RBAC (Roles & Permissions)

#### `roles`

Role definitions.

- `id`: `CHAR(26)` PK (ULID).
- `name`: `VARCHAR(50)` NOT NULL UNIQUE (e.g. `super_admin`, `admin`, `editor`, `author`).
- `display_name`: `VARCHAR(100)` NOT NULL.
- `description`: `TEXT` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `permissions`

Granular permission descriptors.

- `id`: `CHAR(26)` PK (ULID).
- `name`: `VARCHAR(100)` NOT NULL UNIQUE (Syntax: `resource.action`, e.g. `articles.create`).
- `description`: `TEXT` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `role_permissions`

Pivot table mapping permissions to roles.

- `role_id`: `CHAR(26)` FK references `roles(id)` ON DELETE CASCADE.
- `permission_id`: `CHAR(26)` FK references `permissions(id)` ON DELETE CASCADE.
- Primary Key: `(role_id, permission_id)`.

#### `user_roles`

Pivot table mapping roles to users.

- `user_id`: `CHAR(26)` FK references `users(id)` ON DELETE CASCADE.
- `role_id`: `CHAR(26)` FK references `roles(id)` ON DELETE CASCADE.
- Primary Key: `(user_id, role_id)`.

---

### 2.3 Content, Media, & Taxonomy

#### `article_categories`

Article taxonomy classification.

- `id`: `CHAR(26)` PK (ULID).
- `name`: `VARCHAR(100)` NOT NULL.
- `slug`: `VARCHAR(120)` NOT NULL UNIQUE (`uq_article_categories_slug`).
- `description`: `TEXT` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `article_tags`

Article tag taxonomy.

- `id`: `CHAR(26)` PK (ULID).
- `name`: `VARCHAR(100)` NOT NULL (Indexed via `idx_article_tags_name`).
- `slug`: `VARCHAR(100)` NOT NULL UNIQUE (`uq_article_tags_slug`).
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `media`

Centralized media asset library.

- `id`: `CHAR(26)` PK (ULID).
- `uploaded_by`: `CHAR(26)` NOT NULL FK references `users(id)` ON DELETE RESTRICT.
- `filename`: `VARCHAR(255)` NOT NULL.
- `storage_disk`: `VARCHAR(255)` NOT NULL.
- `storage_key`: `VARCHAR(1024)` NOT NULL.
- `url`: `VARCHAR(500)` NOT NULL.
- `mime_type`: `VARCHAR(100)` NOT NULL.
- `size`: `BIGINT` NOT NULL.
- `width`: `INT` NULL.
- `height`: `INT` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

#### `articles`

Article content management.

- `id`: `CHAR(26)` PK (ULID).
- `author_id`: `CHAR(26)` NOT NULL FK references `users(id)` ON DELETE RESTRICT.
- `category_id`: `CHAR(26)` NULL FK references `article_categories(id)` ON DELETE RESTRICT.
- `featured_image_id`: `CHAR(26)` NULL FK references `media(id)` ON DELETE SET NULL.
- `og_image_id`: `CHAR(26)` NULL FK references `media(id)` ON DELETE SET NULL.
- `title`: `VARCHAR(255)` NOT NULL.
- `slug`: `VARCHAR(255)` NOT NULL UNIQUE (`uq_articles_slug`).
- `excerpt`: `TEXT` NULL.
- `content`: `LONGTEXT` NOT NULL (Clean sanitized HTML).
- `status`: `ENUM('draft', 'scheduled', 'published', 'archived')` NOT NULL DEFAULT `'draft'`.
- `is_featured`: `BOOLEAN` NOT NULL DEFAULT `FALSE`.
- `scheduled_at`: `DATETIME` NULL.
- `published_at`: `DATETIME` NULL.
- `meta_title`: `VARCHAR(255)` NULL.
- `meta_description`: `TEXT` NULL.
- `canonical_url`: `VARCHAR(500)` NULL.
- `robots_index`: `BOOLEAN` NOT NULL DEFAULT `TRUE`.
- `robots_follow`: `BOOLEAN` NOT NULL DEFAULT `TRUE`.
- `meta`: `JSON` NULL.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.
- `deleted_at`: `DATETIME` NULL (Soft delete).

#### `article_tag_pivots`

Pivot table for article tags.

- `article_id`: `CHAR(26)` FK references `articles(id)` ON DELETE CASCADE.
- `tag_id`: `CHAR(26)` FK references `article_tags(id)` ON DELETE CASCADE.
- `created_at`: `DATETIME` NOT NULL.
- Primary Key: `(article_id, tag_id)`.

#### `article_media`

Tracks embedded media assets in article content.

- `article_id`: `CHAR(26)` FK references `articles(id)` ON DELETE CASCADE.
- `media_id`: `CHAR(26)` FK references `media(id)` ON DELETE RESTRICT (Protects in-use media from deletion).
- Primary Key: `(article_id, media_id)`.

#### `article_revisions`

Historical snapshot created on every article update.

- `id`: `CHAR(26)` PK (ULID).
- `article_id`: `CHAR(26)` FK references `articles(id)` ON DELETE CASCADE.
- `author_id`: `CHAR(26)` FK references `users(id)` ON DELETE CASCADE.
- `title`: `VARCHAR(255)` NOT NULL.
- `slug`: `VARCHAR(280)` NOT NULL.
- `excerpt`: `TEXT` NULL.
- `content`: `LONGTEXT` NOT NULL.
- `revision_number`: `INT` NOT NULL.
- `created_at`: `DATETIME` NOT NULL.

---

### 2.4 Privacy-Preserving Engagement Analytics

#### `article_analytics_events`

High-frequency raw visitor events.

- `id`: `BIGINT AUTO_INCREMENT` PK.
- `article_id`: `CHAR(26)` FK references `articles(id)` ON DELETE CASCADE.
- `event_id`: `CHAR(26)` NOT NULL UNIQUE (Client idempotency key).
- `visitor_id`: `VARCHAR(64)` NOT NULL (Pseudonymized salted hash).
- `session_id`: `VARCHAR(64)` NULL.
- `event_type`: `ENUM('view', 'read', 'scroll', 'share')` NOT NULL.
- `reading_time_seconds`: `INT` NOT NULL DEFAULT 0.
- `scroll_depth`: `INT` NOT NULL DEFAULT 0.
- `created_at`: `DATETIME` NOT NULL.

#### `article_daily_analytics`

Hourly aggregated engagement rollups per article.

- `id`: `CHAR(26)` PK (ULID).
- `article_id`: `CHAR(26)` FK references `articles(id)` ON DELETE CASCADE.
- `analytics_date`: `DATE` NOT NULL.
- `total_views`: `INT` NOT NULL DEFAULT 0.
- `unique_visitors`: `INT` NOT NULL DEFAULT 0.
- `total_shares`: `INT` NOT NULL DEFAULT 0.
- `total_reading_time`: `BIGINT` NOT NULL DEFAULT 0.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.
- Unique Key: `(article_id, analytics_date)`.

#### article_related

Pivot table for manually curated related articles.

- article_id: CHAR(26) FK references articles(id) ON DELETE CASCADE.
- related_article_id: CHAR(26) FK references articles(id) ON DELETE CASCADE.
- created_at: DATETIME NOT NULL.
- Primary Key: (article_id, related_article_id).

---

### 2.5 Global Settings

#### `settings`

System-wide configuration store for dynamic platform settings.

- `id`: `CHAR(26)` PK (ULID).
- `setting_key`: `VARCHAR(100)` NOT NULL UNIQUE.
- `setting_value`: `JSON` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

**Supported Allowlisted `setting_key` Values:**

- `site_profile` (`site_name`, `tagline`, `description`, `logo_mark_light_media_id`, `logo_mark_light_url`, `logo_mark_dark_media_id`, `logo_mark_dark_url`, `logo_full_light_media_id`, `logo_full_light_url`, `logo_full_dark_media_id`, `logo_full_dark_url`, `favicon_media_id`, `favicon_url`, `footer_text`)
- `seo_defaults` (`title_template`, `default_meta_description`, `default_og_image_id`, `allow_indexing`)
- `social_links` (`github`, `linkedin`, `twitter`, `instagram`, `whatsapp`, `website`, `resume_url`, `email`)
- `maintenance_mode` (`enabled`, `message`, `estimated_end_at`, `retry_after_seconds`)
- `feature_flags` (`registration_enabled`, `analytics_enabled`, `projects_section_enabled`)
- `content_config` (`articles_per_page`, `featured_limit`, `enable_rss`)

---

### 2.6 Landing Page CMS

#### `landing_sections`

Singleton JSON content blocks for the public landing page, keyed by strict allowlist (`000002_create_landing_sections`).

- `id`: `CHAR(26)` PK (ULID).
- `section_key`: `VARCHAR(64)` NOT NULL UNIQUE (`uq_landing_sections_key`).
- `section_value`: `JSON` NOT NULL.
- `updated_by`: `CHAR(26)` NULL FK references `users(id)` ON DELETE SET NULL (`fk_landing_sections_updated_by`).
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.

**Supported Allowlisted `section_key` Values (11 sections):**

`hero`, `about`, `founder_profile`, `services_section`, `numbers_section`, `workflow_section`, `projects_section`, `deck_section`, `clients_section`, `cta_section`, `footer_section`.

---

### 2.7 Portfolio Projects (`000003_create_projects`)

#### `projects`

Stores portfolio case studies and featured projects (`featuredProjects`) with media library references, ordering, and publication status.

- `id`: `CHAR(26)` PK (ULID).
- `slug`: `VARCHAR(150)` NOT NULL UNIQUE (`uq_projects_slug`).
- `name`: `VARCHAR(180)` NOT NULL.
- `tagline`: `VARCHAR(300)` NOT NULL.
- `category`: `VARCHAR(150)` NOT NULL.
- `year`: `VARCHAR(10)` NOT NULL.
- `summary`: `TEXT` NOT NULL.
- `challenge`: `TEXT` NOT NULL.
- `solution`: `TEXT` NOT NULL.
- `deliverables`: `JSON` NOT NULL (Array of strings).
- `metrics`: `JSON` NOT NULL (Array of `{ "label": string, "value": string }`).
- `banner_media_id`: `CHAR(26)` NULL FK references `media(id)` ON DELETE SET NULL (`fk_projects_banner_media`).
- `mobile_banner_media_id`: `CHAR(26)` NULL FK references `media(id)` ON DELETE SET NULL (`fk_projects_mobile_banner_media`).
- `is_featured`: `BOOLEAN` NOT NULL DEFAULT `FALSE`.
- `status`: `ENUM('draft', 'published', 'archived')` NOT NULL DEFAULT `'draft'`.
- `sort_order`: `INT` NOT NULL DEFAULT `0`.
- `created_at`: `DATETIME` NOT NULL.
- `updated_at`: `DATETIME` NOT NULL.
- `deleted_at`: `DATETIME` NULL (Soft delete).
- Composite Index: `idx_projects_status_deleted_featured_sort (status, deleted_at, is_featured, sort_order)`.

---

### 2.8 Public Landing Aggregator Response (`GET /api/v1/landing`)

Synthesized read model (cached in-memory for 30s; invalidated automatically on mutations to `landing_sections`, `projects`, or `settings`) returning 12 root keys:

- `hero`, `about`, `founderProfile`, `servicesSection`, `numbersSection`, `workflowSection`, `projectsSection`, `clientsSection`: sourced from `landing_sections` with default fallbacks when rows are not yet persisted.
- `featuredProjects`: published projects where `is_featured = true` (ordered by `sort_order ASC, created_at DESC`), or `[]` when `settings.feature_flags.projects_section_enabled` is `false`.
- `deckSection`: sourced from `landing_sections` (`deck_section`) with private `deckFileUrl` explicitly omitted.
- `ctaSection`: copywriting from `landing_sections` (`cta_section`) + `email` injected from `settings.social_links.email`.
- `footerSection`: `columns` from `landing_sections` (`footer_section`) + `summary` (`settings.site_profile.description`) and `copyright` (`settings.site_profile.footer_text`).

---

### 2.9 `deck_requests`

Stores lead submissions from the `"Request Full Deck"` modal on the landing page.

- `id`: `CHAR(26)` PK (ULID).
- `name`: `VARCHAR(120)` NOT NULL.
- `email`: `VARCHAR(255)` NOT NULL.
- `company`: `VARCHAR(150)` NOT NULL DEFAULT `''`.
- `timeline`: `VARCHAR(100)` NOT NULL DEFAULT `''`.
- `email_status`: `ENUM('sent', 'failed')` NOT NULL DEFAULT `'sent'`.
- `ip_address`: `VARCHAR(45)` NULL.
- `created_at`: `DATETIME` NOT NULL.
- Indexes: `idx_deck_requests_email (email)`, `idx_deck_requests_created (created_at)`.
