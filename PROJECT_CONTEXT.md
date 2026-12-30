# PROJECT_CONTEXT.md — Lumi Studio Go Service

> Evidence-based technical reference generated from the actual repository state on **2026-12-30** (`develop` branch, HEAD `d1f7af8`).
>
> **Evidence labels used in this document:**
>
> - `VERIFIED` — directly confirmed in source code, schema/migrations, or config files.
> - `DOCUMENTED` — stated in existing repository docs (`README.md`, `docs/*`), not independently executed/verified.
> - `INFERRED` — reasonably inferred from code structure or naming.
> - `NOT VERIFIED` — insufficient runtime/environment evidence in this session.
> - `NOT FOUND` — absent after inspecting the repository.

---

## 1. Project Overview

| Field               | Value                                                                                                                                                                                                                                                                                     | Evidence                                                                              |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| **Project Name**    | `lumistudio-go-service` (`github.com/mochammadbagas/lumistudio-go-service`)                                                                                                                                                                                                               | `VERIFIED` (`go.mod`)                                                                 |
| **Project Type**    | **Backend Only** — RESTful HTTP API service (no frontend application in repo)                                                                                                                                                                                                             | `VERIFIED`                                                                            |
| **Main Purpose**    | Backend API for Lumi Studio providing authentication & RBAC, user management, article/blog CMS (with categories, tags, revisions, analytics), media library, global site settings & maintenance mode, landing page CMS, portfolio projects CMS, and private portfolio deck lead requests. | `VERIFIED` (`cmd/server/main.go`, `internal/routes/routes.go`, `db/migrations/*.sql`) |
| **Primary Runtime** | Go (`1.26.0` in `go.mod`, `golang:1.26-alpine` builder in `Dockerfile`) + MySQL (`8.4` in `compose.yaml` / `compose.prod.yaml`)                                                                                                                                                           | `VERIFIED`                                                                            |
| **Current State**   | Active backend implementation with 4 SQL migrations, 22 tables, modular Clean Architecture layers, unit test suite across packages, Docker multi-stage build, and GitHub Actions CI/CD workflows.                                                                                         | `VERIFIED`                                                                            |

---

## 2. Technology Stack

Versions below are verified directly from `go.mod`, `Dockerfile`, and `compose*.yaml`.

| Category       | Technology                                                               | Version                             | Purpose                                                                                               |
| -------------- | ------------------------------------------------------------------------ | ----------------------------------- | ----------------------------------------------------------------------------------------------------- |
| Language       | Go                                                                       | `1.26.0`                            | Compiled backend service (`go.mod`)                                                                   |
| HTTP Router    | `github.com/go-chi/chi/v5`                                               | `v5.5.0`                            | Routing, grouping, RequestID, Timeout middleware                                                      |
| CORS           | `github.com/go-chi/cors`                                                 | `v1.2.2`                            | Cross-origin resource sharing middleware                                                              |
| Rate Limiting  | `github.com/go-chi/httprate`                                             | `v0.16.1`                           | In-memory IP-based rate limiting                                                                      |
| Database       | MySQL (`compose.yaml`, `compose.prod.yaml`)                              | `8.4`                               | Primary relational database (InnoDB, `utf8mb4_0900_ai_ci`)                                            |
| MySQL Driver   | `github.com/go-sql-driver/mysql`                                         | `v1.8.1`                            | `database/sql` driver                                                                                 |
| Migrations     | `github.com/golang-migrate/migrate/v4`                                   | `v4.20.1`                           | Embedded SQL migration runner via `iofs` (`db/embed.go`)                                              |
| Query Codegen  | `sqlc`                                                                   | config `version: "2"` (`sqlc.yaml`) | Generates type-safe Go queries in `internal/repository/sqlc/` (CLI binary version not pinned in repo) |
| Auth (JWT)     | `github.com/golang-jwt/jwt/v5`                                           | `v5.3.1`                            | HS256 access token signing & validation                                                               |
| Password Hash  | `github.com/alexedwards/argon2id`                                        | `v1.0.0`                            | Argon2id password hashing (`argon2id.DefaultParams`)                                                  |
| Entity IDs     | `github.com/oklog/ulid/v2`                                               | `v2.1.2`                            | Sortable 26-char ULID (`CHAR(26)`) identifiers                                                        |
| HTML Sanitizer | `github.com/microcosm-cc/bluemonday`                                     | `v1.0.27`                           | UGC HTML sanitization against XSS                                                                     |
| HTML Parsing   | `golang.org/x/net`                                                       | `v0.63.0`                           | DOM parsing for `<img data-media-id>` extraction                                                      |
| Image Decoding | `golang.org/x/image`                                                     | `v0.48.0`                           | WebP image config decoding (plus stdlib jpeg/png/gif)                                                 |
| Object Storage | `github.com/aws/aws-sdk-go-v2` (+ `config`, `credentials`, `service/s3`) | `v1.48.0` (`s3 v1.114.10`)          | AWS S3 / Cloudflare R2 / MinIO-compatible object storage                                              |
| Email Delivery | Resend REST API (`net/http`)                                             | N/A                                 | Transactional emails via `https://api.resend.com/emails`                                              |
| Env Loader     | `github.com/joho/godotenv`                                               | `v1.5.1`                            | Loads `.env` in local development                                                                     |
| Logging        | Go stdlib `log/slog`                                                     | Go stdlib                           | Structured text/JSON logging                                                                          |
| Container      | Docker (`golang:1.26-alpine` → `alpine:3.22`)                            | Multi-stage                         | Production static binary (`CGO_ENABLED=0`) running as non-root `appuser` (UID `10001`)                |
| Orchestration  | Docker Compose (`compose.yaml`, `compose.prod.yaml`)                     | N/A                                 | Local & VPS container stack (`mysql` + `api`)                                                         |
| CI/CD          | GitHub Actions (`.github/workflows/ci.yml`, `cd.yml`)                    | N/A                                 | CI tests/vet/docker build; CD build/push to GHCR + SSH VPS deploy                                     |
| Dev Hot Reload | Air (`.air.toml`)                                                        | Not pinned                          | Local live-reload configuration                                                                       |

---

## 3. Architecture

### 3.1 Architectural Style (`VERIFIED`)

Modular **layered monolith (Clean Architecture style)** with explicit dependency wiring in `cmd/server/main.go`:

```text
HTTP Request
  → Chi Router & Global Middleware (internal/routes/routes.go, internal/middleware/)
      ├── RequestID (chi)
      ├── TrustedClientIP (TRUSTED_PROXIES CIDR/IP aware)
      ├── Logger (structured slog)
      ├── Recoverer (panic capture → JSON 500)
      ├── Timeout (30s, chi)
      ├── SecurityHeaders (OWASP headers, conditional HSTS)
      ├── CORS (ALLOWED_ORIGINS)
      └── MaintenanceMode (503 + Retry-After on public routes; admin/super_admin bypass)
  → Handlers (internal/handlers/)
      ├── Multipart / JSON decoding & limits
      ├── Route-level auth (JWTAuthMiddleware) & RBAC (RequirePermission)
      └── Mapping domain errors → standard JSON envelope (internal/utils/response.go)
  → Services (internal/service/)
      ├── Business rules, validation (internal/models/), caching
      ├── Plug-in adapters: Mailer (internal/mailer/), Storage (internal/storage/)
      └── Side effects: cache invalidation callbacks (SetOnMutate), async email goroutines
  → Repositories (internal/repository/)
      ├── Thin wrappers over generated sqlc Queries (internal/repository/sqlc/)
      └── MySQL 8.4 (database/sql, multiStatements=false on main pool)
```

### 3.2 Startup & Shutdown Lifecycle (`VERIFIED`, `cmd/server/main.go`)

1. Parse `-fresh` flag (hard-blocked with `os.Exit(1)` if `APP_ENV=production`).
2. Load config (`config.Load()`); hard-fails in production if `JWT_SECRET` is default or `< 32` chars.
3. Init `slog` logger (`logger.Init(cfg)`).
4. Init DB: auto-create DB if absent → run embedded `golang-migrate` migrations on a **separate** `multiStatements=true` connection → close it → open main pool with `multiStatements=false` → run RBAC & initial admin seeder (`database.Seed`).
5. Construct repositories, mailer (`mailer.NewWithError`), storage (`storage.NewWithError`), services, handlers, and Chi router.
6. Register cache invalidation callbacks: `landingSectionSvc`, `projectSvc`, and `settingSvc` all call `landingAggregatorSvc.InvalidateCache` on mutation.
7. Launch 4 native Go background goroutines (no Redis/broker):
   - Token cleanup (`startTokenCleanup`, every `24h`, runs once on startup)
   - Scheduled article publisher (`worker.StartScheduledPublisher`, every `1m`, runs once on startup)
   - Daily analytics aggregator & 30-day raw event pruner (`worker.StartAnalyticsAggregator`, every `1h`, runs once on startup)
   - Permission cache sweeper (`middleware.StartPermissionCacheSweeper`, every `5m`)
8. Run `http.Server` (`ReadHeaderTimeout: 5s`, `ReadTimeout: 30s`, `WriteTimeout: 60s`, `IdleTimeout: 60s`). On `SIGINT`/`SIGTERM`: graceful HTTP shutdown (`10s` timeout), cancel worker context, wait up to `5s` for workers.

### 3.3 In-Memory State & Caching (`VERIFIED`)

All caches and revocation stores are **process-local (in-memory)** — no Redis or distributed cache exists:

- **User permission cache**: `sync.Map`, TTL `1m`, swept every `5m` (`internal/middleware/auth.go`). Explicitly cleared on mutation via `ClearUserPermissionCache`.
- **JWT access token revocation cutoff**: `sync.Map` (`userTokenValidAfter`), default TTL `20m` (`internal/utils/token_revocation.go`).
- **Public settings cache**: `sync.RWMutex`, TTL `30s` (`internal/service/setting_service.go`).
- **Public landing aggregator cache**: `sync.RWMutex` + monotonic `cacheVersion` guard against stale repopulation, TTL `30s` (`internal/service/landing_aggregator_service.go`).
- **Rate limiters**: `httprate` in-memory buckets (`internal/routes/routes.go`).

---

## 4. Repository Structure

```text
lumistudio-go-service/
├── cmd/server/main.go               # Application entrypoint, DI wiring, background workers, graceful shutdown
├── db/
│   ├── embed.go                     # //go:embed migrations/*.sql
│   ├── migrations/                  # 4 sequential up/down MySQL migrations (000001..000004)
│   └── queries/                     # 21 SQL source files for sqlc code generation
├── internal/
│   ├── config/                      # Runtime environment config loader & production guards
│   ├── database/                    # MySQL pool init, embedded golang-migrate runner, RBAC/admin seeder
│   ├── handlers/                    # HTTP handlers (auth, user, admin users, roles/perms, articles, categories, tags, media, analytics, settings, landing CMS, projects, deck requests)
│   ├── logger/                      # Structured slog initialization
│   ├── mailer/                      # Pluggable Mailer interface + LogMailer & ResendMailer
│   ├── middleware/                  # Auth/RBAC, TrustedClientIP, CORS, MaintenanceMode, SecurityHeaders, Recoverer, Logger
│   ├── models/                      # Domain structs, DTOs, allowlists, multi-field Validate() methods
│   ├── repository/                  # Repository interfaces & implementations + generated sqlc/ package
│   ├── routes/                      # Chi router setup, route registration, rate limiters, static uploads server
│   ├── service/                     # Business logic layer, caching, HTML sanitization, orchestration
│   ├── storage/                     # Pluggable Storage interface + LocalStorage & S3/R2Storage
│   ├── utils/                       # JWT, token revocation map, ULID, HTML sanitization, pagination, JSON response/error helpers, validation, slug
│   └── worker/                      # Scheduled article publisher & hourly analytics aggregator/pruner
├── docs/                            # Extensive existing docs (backend/, devops/, frontend/, overview/, planning/, tools/postman_collection.json)
├── .github/
│   ├── workflows/ci.yml             # CI: mod tidy check, go vet, go test -race -cover, docker build
│   ├── workflows/cd.yml             # CD: push Docker image to GHCR, SSH deploy to VPS + /health/ready poll
│   └── pull_request_template*.md    # PR & hotfix templates
├── .air.toml                        # Local live reload config
├── .env*.example                    # Environment variable templates (local, docker, mysql)
├── api.http                         # VS Code REST Client collection
├── compose.yaml                     # Local Docker Compose (mysql 8.4 + api build)
├── compose.prod.yaml                # Prod Docker Compose (mysql 8.4 + ghcr.io image + api healthcheck)
├── Dockerfile                       # Multi-stage Alpine Go build (non-root appuser)
├── go.mod / go.sum                  # Go module manifest & lockfile
├── sqlc.yaml                        # sqlc v2 generation config
└── uploads/                         # Local upload directory (runtime target for STORAGE_DRIVER=local)
```

---

## 5. Backend Documentation

### 5.1 API & Routing (`VERIFIED` from `internal/routes/routes.go`)

Error envelope (`internal/utils/response.go`): `{ "code": "...", "error": "...", "message": "...", "errors": { ... } }` (with `errors` omitted when empty). Custom JSON `404 NOT_FOUND` and `405 METHOD_NOT_ALLOWED` handlers are registered.

#### Infrastructure & SEO Aliases

| Method | Endpoint                                              | Handler / Behavior                                                                      | Auth   |
| ------ | ----------------------------------------------------- | --------------------------------------------------------------------------------------- | ------ |
| `GET`  | `/health`                                             | DB ping (`2s` timeout); `200` `{"status":"ok","database":"healthy"}` or `503`           | Public |
| `GET`  | `/health/live`                                        | Liveness probe; `200` `{"status":"live"}`                                               | Public |
| `GET`  | `/health/ready`                                       | Readiness DB ping (`2s` timeout); `200` or `503`                                        | Public |
| `GET`  | `/uploads/*`                                          | Static file server over `UPLOAD_DIR` with directory listing disabled (`noDirListingFS`) | Public |
| `GET`  | `/blog/{slug}`, `/articles/{slug}`, `/journal/{slug}` | Alias to `publicArticleHandler.Get`                                                     | Public |
| `GET`  | `/article-categories/{slug}`                          | Alias to `publicArticleCategoryHandler.ListArticlesByCategory`                          | Public |

#### Public API (`/api/v1`)

| Method | Endpoint                                     | Handler                                               | Notes / Rate Limit                                          |
| ------ | -------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------------- |
| `GET`  | `/api/v1/articles`                           | `publicArticleHandler.List`                           | Published articles                                          |
| `GET`  | `/api/v1/articles/{slug}`                    | `publicArticleHandler.Get`                            | Article detail by slug                                      |
| `POST` | `/api/v1/articles/{id}/analytics`            | `analyticsHandler.RecordEvent`                        | `60 req/min/IP` (`analyticsLimiter`)                        |
| `GET`  | `/api/v1/article-categories`                 | `publicArticleCategoryHandler.List`                   | Public categories                                           |
| `GET`  | `/api/v1/article-categories/{slug}/articles` | `publicArticleCategoryHandler.ListArticlesByCategory` | Articles in category                                        |
| `GET`  | `/api/v1/article-tags`                       | `articleTagHandler.ListPublic`                        | Public tags                                                 |
| `GET`  | `/api/v1/settings/public`                    | `settingHandler.GetPublic`                            | Bypasses maintenance mode                                   |
| `GET`  | `/api/v1/landing`                            | `publicLandingHandler.Get`                            | Cached 12-root-key payload; strips private `deckFileUrl`    |
| `GET`  | `/api/v1/projects`                           | `publicProjectHandler.List`                           | Public portfolio projects                                   |
| `GET`  | `/api/v1/projects/{slug}`                    | `publicProjectHandler.Get`                            | Project detail by slug                                      |
| `POST` | `/api/v1/deck-requests`                      | `publicDeckRequestHandler.Create`                     | `5 req/min/IP` (`deckRequestLimiter`), 5-min email cooldown |

#### Authentication (`/api/v1/auth`)

All public auth routes share `authLimiter` (`10 req/min/IP`) and bypass maintenance mode.

| Method | Endpoint                           | Handler                          | Auth                   |
| ------ | ---------------------------------- | -------------------------------- | ---------------------- |
| `POST` | `/api/v1/auth/register`            | `authHandler.Register`           | Public + `authLimiter` |
| `POST` | `/api/v1/auth/login`               | `authHandler.Login`              | Public + `authLimiter` |
| `POST` | `/api/v1/auth/refresh`             | `authHandler.RefreshToken`       | Public + `authLimiter` |
| `POST` | `/api/v1/auth/logout`              | `authHandler.Logout`             | Public + `authLimiter` |
| `POST` | `/api/v1/auth/forgot-password`     | `authHandler.ForgotPassword`     | Public + `authLimiter` |
| `POST` | `/api/v1/auth/reset-password`      | `authHandler.ResetPassword`      | Public + `authLimiter` |
| `POST` | `/api/v1/auth/verify-email`        | `authHandler.VerifyEmail`        | Public + `authLimiter` |
| `POST` | `/api/v1/auth/resend-verification` | `authHandler.ResendVerification` | Public + `authLimiter` |
| `POST` | `/api/v1/auth/change-password`     | `authHandler.ChangePassword`     | JWT Bearer             |
| `POST` | `/api/v1/auth/logout-all`          | `authHandler.LogoutAll`          | JWT Bearer             |

#### User Self-Service (`/api/v1/users`)

| Method   | Endpoint                             | Handler                          | Auth                                 |
| -------- | ------------------------------------ | -------------------------------- | ------------------------------------ |
| `POST`   | `/api/v1/users/email/confirm-change` | `userHandler.ConfirmEmailChange` | Public (token-gated) + `authLimiter` |
| `GET`    | `/api/v1/users/me`                   | `userHandler.GetProfile`         | JWT Bearer                           |
| `PUT`    | `/api/v1/users/profile`              | `userHandler.UpdateProfile`      | JWT Bearer                           |
| `POST`   | `/api/v1/users/avatar`               | `userHandler.UploadAvatar`       | JWT Bearer                           |
| `DELETE` | `/api/v1/users/avatar`               | `userHandler.DeleteAvatar`       | JWT Bearer                           |
| `PUT`    | `/api/v1/users/username`             | `userHandler.UpdateUsername`     | JWT Bearer                           |
| `GET`    | `/api/v1/users/status`               | `userHandler.GetStatus`          | JWT Bearer                           |
| `POST`   | `/api/v1/users/email/request-change` | `userHandler.RequestEmailChange` | JWT Bearer                           |

#### Admin API (`/api/v1/admin`)

All routes require `JWTAuthMiddleware` AND `RequirePermission(<perm>, userRepo)`.

| Resource               | Endpoints                                                                                                                                                                                                                                                                               | Required Permission         |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- |
| **Articles**           | `GET /articles`, `GET /articles/{id}`, `GET /articles/{id}/revisions`                                                                                                                                                                                                                   | `articles.read`             |
|                        | `POST /articles`                                                                                                                                                                                                                                                                        | `articles.create`           |
|                        | `PUT /articles/{id}`                                                                                                                                                                                                                                                                    | `articles.update`           |
|                        | `DELETE /articles/{id}`                                                                                                                                                                                                                                                                 | `articles.delete`           |
|                        | `GET /articles/{id}/analytics`                                                                                                                                                                                                                                                          | `analytics.read`            |
| **Article Categories** | `GET/POST /article-categories`, `GET/PUT/DELETE /article-categories/{id}`                                                                                                                                                                                                               | `article_categories.manage` |
| **Article Tags**       | `GET /article-tags`, `GET /article-tags/{id}`                                                                                                                                                                                                                                           | `article_tags.read`         |
|                        | `POST /article-tags`                                                                                                                                                                                                                                                                    | `article_tags.create`       |
|                        | `PUT /article-tags/{id}`                                                                                                                                                                                                                                                                | `article_tags.update`       |
|                        | `DELETE /article-tags/{id}`                                                                                                                                                                                                                                                             | `article_tags.delete`       |
| **Media Library**      | `GET /media`, `GET /media/{id}`                                                                                                                                                                                                                                                         | `media.read`                |
|                        | `POST /media`                                                                                                                                                                                                                                                                           | `media.upload`              |
|                        | `DELETE /media/{id}`                                                                                                                                                                                                                                                                    | `media.delete`              |
| **Analytics**          | `GET /analytics/overview`                                                                                                                                                                                                                                                               | `analytics.read`            |
| **Roles**              | `GET /roles`, `GET /roles/{id}`                                                                                                                                                                                                                                                         | `roles.read`                |
|                        | `POST /roles`                                                                                                                                                                                                                                                                           | `roles.create`              |
|                        | `PUT /roles/{id}`, `PUT /roles/{id}/permissions`                                                                                                                                                                                                                                        | `roles.update`              |
|                        | `DELETE /roles/{id}`                                                                                                                                                                                                                                                                    | `roles.delete`              |
| **Permissions**        | `GET /permissions`, `GET /permissions/{id}`                                                                                                                                                                                                                                             | `permissions.read`          |
|                        | `POST /permissions`                                                                                                                                                                                                                                                                     | `permissions.create`        |
|                        | `PUT /permissions/{id}`                                                                                                                                                                                                                                                                 | `permissions.update`        |
|                        | `DELETE /permissions/{id}`                                                                                                                                                                                                                                                              | `permissions.delete`        |
| **Users (Admin)**      | `GET /users`, `GET /users/{id}`                                                                                                                                                                                                                                                         | `users.read`                |
|                        | `PUT /users/{id}`, `PUT /users/{id}/status`                                                                                                                                                                                                                                             | `users.update`              |
|                        | `PUT /users/{id}/roles` (also rate-limited `10 req/min/IP`)                                                                                                                                                                                                                             | `users.update`              |
|                        | `DELETE /users/{id}`                                                                                                                                                                                                                                                                    | `users.delete`              |
| **Settings**           | `GET /settings`, `GET/PUT /settings/{key}`, `POST/DELETE /settings/assets/{slot}`                                                                                                                                                                                                       | `settings.manage`           |
| **Landing CMS**        | `GET /landing/sections`, `GET /landing/sections/{key}`                                                                                                                                                                                                                                  | `landing.read`              |
|                        | `PUT /landing/sections/{key}`                                                                                                                                                                                                                                                           | `landing.manage`            |
|                        | `POST/DELETE /landing/hero/mascot`, `/landing/about/mascot`, `/landing/founder/photo`, `/landing/founder/credentials/{index}/logo`, `/landing/ambient/{slot}`, `/landing/services/cards/{key}/image`, `/landing/clients/groups/{groupKey}/brands/{brandKey}/logo`, `/landing/deck/file` | `landing.manage`            |
| **Projects CMS**       | `GET /projects`, `GET /projects/{id}`                                                                                                                                                                                                                                                   | `projects.read`             |
|                        | `POST /projects`                                                                                                                                                                                                                                                                        | `projects.create`           |
|                        | `PUT /projects/reorder`, `PUT /projects/{id}`                                                                                                                                                                                                                                           | `projects.update`           |
|                        | `DELETE /projects/{id}`                                                                                                                                                                                                                                                                 | `projects.delete`           |
| **Deck Requests**      | `GET /deck-requests`                                                                                                                                                                                                                                                                    | `landing.read`              |

### 5.2 Authentication & Authorization (`VERIFIED`)

- **Access Token**: HS256 JWT (`iss: lumistudio-go-service`, default TTL `15m`) carrying `user_id`, `username`, `email`, `role`, `roles[]`. Passed via `Authorization: Bearer <token>`.
- **Refresh Token**: 32 random bytes hex-encoded (64 chars), stored in `refresh_tokens` as SHA-256 hash with `token_family` lineage and `is_revoked` flag (default TTL `7d`). Rotation and reuse detection are implemented in `internal/service/auth_service.go`.
- **One-Time Auth Tokens**: `auth_tokens` table supports `password_reset`, `email_verification`, `email_change` (SHA-256 hashed, `is_used`, `expires_at`).
- **Password Hashing**: `argon2id.CreateHash(..., argon2id.DefaultParams)`.
- **RBAC**: Multi-role via `user_roles` + `role_permissions`. `RequirePermission` verifies active user status in DB (cached `1m` in memory), grants wildcard bypass only when **both** JWT claim `IsSuperAdmin()` **and** DB role `super_admin` are true, otherwise checks exact permission match or `*`.
- **Revocation**: `utils.InvalidateUserTokens(userID)` invalidates access tokens in memory (`sync.Map`, TTL `20m`).
- **Maintenance Bypass**: Active `admin` or `super_admin` Bearer tokens can still access public routes during maintenance mode; responses receive `Cache-Control: private, no-store` and `Vary: Authorization`.

### 5.3 Database Schema & Migrations (`VERIFIED` from `db/migrations/*.up.sql`)

All tables use `InnoDB`, `utf8mb4`, `utf8mb4_0900_ai_ci`, and `CHAR(26)` ULID primary keys (except analytics event/daily tables which use `BIGINT AUTO_INCREMENT`).

| Migration                               | Tables Created                                                                                                                                                                                                                                                                                                                                                                       |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `000001_init_schema.up.sql`             | `users`, `user_profiles`, `refresh_tokens`, `auth_tokens`, `roles`, `permissions`, `role_permissions`, `user_roles`, `article_categories`, `article_tags`, `media`, `articles` (soft-delete `deleted_at`, SEO fields, `meta` JSON), `article_tag_pivots`, `article_media`, `article_revisions`, `article_related`, `article_analytics_events`, `article_daily_analytics`, `settings` |
| `000002_create_landing_sections.up.sql` | `landing_sections` (`section_key` unique, `section_value` JSON, `updated_by` FK `users.id` ON DELETE SET NULL)                                                                                                                                                                                                                                                                       |
| `000003_create_projects.up.sql`         | `projects` (unique `slug`, `deliverables`/`metrics` JSON, `banner_media_id`/`mobile_banner_media_id` FK `media.id` ON DELETE SET NULL, `is_featured`, `status` ENUM `draft`/`published`/`archived`, `sort_order`, soft-delete `deleted_at`)                                                                                                                                          |
| `000004_create_deck_requests.up.sql`    | `deck_requests` (`name`, `email`, `company`, `timeline`, `email_status` ENUM `sent`/`failed`, `ip_address`, `created_at`)                                                                                                                                                                                                                                                            |

**Key Constraints & Relationships**:

- `articles.author_id` → `users.id` (`ON DELETE RESTRICT`), `articles.category_id` → `article_categories.id` (`ON DELETE RESTRICT`), `featured_image_id`/`og_image_id` → `media.id` (`ON DELETE SET NULL`).
- `article_media.media_id` → `media.id` (`ON DELETE RESTRICT`), preventing deletion of embedded media.
- `media.uploaded_by` → `users.id` (`ON DELETE RESTRICT`).
- Cascading deletes on `user_profiles`, `refresh_tokens`, `auth_tokens`, `role_permissions`, `user_roles`, `article_tag_pivots`, `article_revisions`, `article_related`, `article_analytics_events`, `article_daily_analytics`.

**Migration & Seeder Mechanisms**:

- Embedded via `db/embed.go` (`//go:embed migrations/*.sql`) and executed automatically on server startup via `golang-migrate` (`internal/database/migrate.go`).
- `-fresh` drops all base tables in the target schema (disabling FK checks on one session connection) before re-running migrations; blocked when `APP_ENV=production`.
- `database.Seed` (`internal/database/seeder.go`) seeds **only**:
  - 3 roles: `super_admin`, `admin`, `user`.
  - 32 permissions (`users.{read,create,update,delete}`, `roles.*`, `permissions.*`, `articles.*`, `article_categories.manage`, `article_tags.*`, `media.{read,upload,delete}`, `analytics.read`, `settings.manage`, `landing.{read,manage}`, `projects.*`).
  - `role_permissions` mappings (`super_admin`: all 32; `admin`: 21; `user`: `articles.read`).
  - Initial `super_admin` user (username `admin`, email `ADMIN_EMAIL`) **only when `users` table is empty**. Refuses default/empty `ADMIN_PASSWORD` when `APP_ENV=production`.

### 5.4 Other Backend Components (`VERIFIED`)

- **Settings Allowlist (`internal/models/setting.go`)**: 6 keys (`site_profile`, `seo_defaults`, `social_links`, `maintenance_mode`, `feature_flags`, `content_config`) and 7 upload asset slots (`logo_mark_light`, `logo_mark_dark`, `logo_full_light`, `logo_full_dark`, `favicon`, `og_image`, `resume`).
- **Landing CMS Allowlist (`internal/models/landing_section.go`)**: 11 section keys (`hero`, `about`, `founder_profile`, `services_section`, `numbers_section`, `workflow_section`, `projects_section`, `deck_section`, `clients_section`, `cta_section`, `footer_section`). Public endpoint `GET /api/v1/landing` aggregates them with `featuredProjects` and selected settings fields into 12 root keys (omitting private `deckFileUrl`).
- **Media Uploads (`internal/handlers/media_handler.go`, `internal/service/media_service.go`)**: `10MB` max (`MaxBytesReader`), accepts `.jpg/.jpeg/.png/.webp/.gif` with magic-byte sniffing (`http.DetectContentType`), extracts image dimensions (`width`/`height`), saves with `<ULID><ext>` filename.
- **Deck Requests (`internal/service/deck_request_service.go`)**: Validates input, checks configured deck PDF URL, enforces `5m` per-email cooldown (`HasRecentByEmail`), persists lead first, then sends visitor PDF link email + studio notification email with `10s` timeout. Updates `email_status` to `failed` if visitor email fails while retaining the lead.
- **Analytics (`internal/service/analytics_service.go`)**: Privacy-preserving `visitor_id = SHA-256(ip + "|" + userAgent + "|" + salt + "-" + YYYY-MM)`. Raw events older than 30 days are pruned hourly.
- **Background Workers (`cmd/server/main.go`, `internal/worker/`)**: 4 goroutines using `time.Ticker` and `context.Context` cancellation (zero external broker).

---

## 6. Frontend Documentation

`NOT FOUND` — This repository contains backend Go source code, SQL migrations, API docs, and Postman/REST Client collections only. No frontend application source code exists in this repository.

---

## 7. Features & Functionalities

| Feature                                                       | Module                               | Description                                                                                               | Status      |
| ------------------------------------------------------------- | ------------------------------------ | --------------------------------------------------------------------------------------------------------- | ----------- |
| Authentication (Register, Login, Refresh, Logout, Logout-All) | `auth`                               | JWT access + SHA-256 refresh token rotation with family lineage                                           | IMPLEMENTED |
| Email Verification & Password Reset                           | `auth`                               | One-time `auth_tokens` with Resend/Log mailer                                                             | IMPLEMENTED |
| User Profile, Username, Avatar, Email Change                  | `users`                              | Self-service profile management + confirm-change token flow                                               | IMPLEMENTED |
| Admin User Management                                         | `admin/users`                        | List, get, update, status toggle, role assignment (rate-limited), delete                                  | IMPLEMENTED |
| Admin Create User                                             | `admin/users`                        | `users.create` permission seeded, but no `POST /api/v1/admin/users` route                                 | NOT FOUND   |
| RBAC Roles & Permissions CRUD                                 | `rbac`                               | Full CRUD + role-permission assignment + cached `RequirePermission`                                       | IMPLEMENTED |
| Articles CMS                                                  | `articles`                           | Public read + SEO aliases, admin CRUD, HTML sanitization, revisions, scheduled publishing                 | IMPLEMENTED |
| Article Categories & Tags                                     | `article_categories`, `article_tags` | Public read + admin CRUD                                                                                  | IMPLEMENTED |
| Media Library                                                 | `media`                              | 10MB image upload with magic-byte check, dimensions, local/S3/R2 storage                                  | IMPLEMENTED |
| Article Analytics                                             | `analytics`                          | Pseudonymized event ingestion, hourly daily rollup, 30-day raw retention, overview/article reports        | IMPLEMENTED |
| Global Settings & Maintenance Mode                            | `settings`                           | 6 allowlisted setting keys, 4 logo variants + favicon/og_image/resume assets, 503 gate with admin preview | IMPLEMENTED |
| Landing Page CMS                                              | `landing`                            | 11 editable singleton sections, asset uploads, cached 12-root-key public aggregator                       | IMPLEMENTED |
| Portfolio Projects CMS                                        | `projects`                           | Public list/detail + admin CRUD & reorder, featured flag feeding `/api/v1/landing`                        | IMPLEMENTED |
| Private Portfolio Deck Requests                               | `deck_requests`                      | Rate-limited lead submission, 5m email cooldown, visitor PDF email + admin alert, admin list              | IMPLEMENTED |
| Health & Readiness Probes                                     | `routes`                             | `/health`, `/health/live`, `/health/ready`                                                                | IMPLEMENTED |
| Distributed Cache / Redis                                     | N/A                                  | All caching, rate limiting, and token revocation are in-memory only                                       | NOT FOUND   |

---

## 8. Integrations & Dependencies

| Service / Dependency               | Purpose                                                                                       | Location                                                 | Method                                                            | Config Env Vars                                                                                                                                                      |
| ---------------------------------- | --------------------------------------------------------------------------------------------- | -------------------------------------------------------- | ----------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **MySQL 8.4**                      | Primary relational database                                                                   | `internal/database/`, `internal/repository/`             | TCP (`go-sql-driver/mysql`)                                       | `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME_MINUTES`, `DB_CONN_MAX_IDLE_TIME_MINUTES` |
| **Resend API**                     | Transactional email (reset password, verify email, email change, portfolio deck, admin alert) | `internal/mailer/resend_mailer.go`                       | HTTPS `POST https://api.resend.com/emails` (`10s` timeout)        | `MAILER_DRIVER` (`log`/`resend`), `RESEND_API_KEY`, `MAIL_FROM`, `FRONTEND_URL`                                                                                      |
| **AWS S3 / Cloudflare R2 / MinIO** | Cloud object storage for uploaded media/assets                                                | `internal/storage/s3.go`                                 | AWS SDK v2 S3 API (`UsePathStyle: true`)                          | `STORAGE_DRIVER` (`local`/`s3`/`r2`), `S3_BUCKET`, `S3_REGION`, `S3_ENDPOINT`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `S3_PUBLIC_URL`                           |
| **Local Filesystem**               | Dev/fallback upload storage served at `/uploads/*`                                            | `internal/storage/local.go`, `internal/routes/routes.go` | Local disk I/O                                                    | `UPLOAD_DIR`                                                                                                                                                         |
| **GHCR & VPS (SSH)**               | Container image registry & remote deploy                                                      | `.github/workflows/cd.yml`                               | GitHub Actions `docker/build-push-action` + `appleboy/ssh-action` | GitHub Secrets: `GITHUB_TOKEN`, `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_PORT`                                                                                    |

_(No actual secret values are recorded in this document.)_

---

## 9. Security

### Verified Protections (`VERIFIED`)

- **Password storage**: Argon2id (`github.com/alexedwards/argon2id`).
- **Token hashing**: Refresh tokens & one-time auth tokens stored as SHA-256 hex digests; JWT validated strictly with HMAC signing method check and `iss` verification.
- **Production guards**: `-fresh` blocked in `production`; default or `< 32`-char `JWT_SECRET` exits process; default/empty `ADMIN_PASSWORD` blocks initial admin seeding in production; missing `RESEND_API_KEY` or incomplete S3/R2 creds fail startup in production.
- **SQL injection defense**: Parameterized queries generated via `sqlc`; main runtime DB pool keeps `multiStatements=false`; `ensureDatabaseExists` validates `DB_NAME` with `^[a-zA-Z0-9_]+$`.
- **XSS / HTML sanitization**: `bluemonday.UGCPolicy()` in `internal/utils/html.go`; `html.EscapeString` on dynamic email fields in `resend_mailer.go`.
- **File upload validation**: `http.MaxBytesReader` (`10MB` for media), extension allowlist + magic-byte sniffing (`http.DetectContentType`), `filepath.Base` sanitization, `noDirListingFS` on `/uploads/*`.
- **S3 delete guard**: `s3Storage.isManagedURL` validates scheme, host, and path prefix before deleting bucket objects.
- **Security headers**: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `X-XSS-Protection`, `Content-Security-Policy`, conditional `Strict-Transport-Security`.
- **Rate limiting**: `httprate` on auth endpoints (`10/min/IP`), role assignment (`10/min/IP`), analytics (`60/min/IP`), deck requests (`5/min/IP`), using `TrustedClientIP` (`TRUSTED_PROXIES`).
- **CORS**: Explicit `ALLOWED_ORIGINS` list, `AllowCredentials: true`, explicit methods & headers.
- **Panic recovery**: `middleware.Recoverer` logs stack trace internally and returns generic JSON `500`.
- **Private data protection**: `PublicLandingDeckSection` strips `deckFileUrl` from public `/api/v1/landing` responses.
- **Production auth header redaction**: `middleware.Logger` masks `Authorization` Bearer tokens when `APP_ENV=production`.

### Gaps / Nuances Observed (`VERIFIED`)

- **In-memory revocation & rate limits**: `utils.userTokenValidAfter`, `middleware.userPermCache`, and `httprate` are per-process only; they do not survive restarts or share state across multiple replicas.
- **Non-production log exposure**: When `APP_ENV != "production"`, `middleware.Logger` logs the full unmasked `Authorization` header (`internal/middleware/logger.go`).
- **Conditional HSTS trust**: `SecurityHeaders` sets HSTS based on `r.Header.Get("X-Forwarded-Proto") == "https"` without verifying `TRUSTED_PROXIES`.
- **Config warnings (non-fatal)**: In production, `COOKIE_SECURE=false` and default `ADMIN_PASSWORD` only log `slog.Warn` in `config.Load()` (though `seeder.go` blocks seeding with default password if `users` is empty).

---

## 10. Testing & Quality Assurance

- **Framework**: Go standard `testing` package (`*_test.go` files across `config`, `database`, `handlers`, `logger`, `mailer`, `middleware`, `models`, `routes`, `service`, `storage`, `utils`, `worker`).
- **CI Checks (`.github/workflows/ci.yml`)**:
  - `go mod tidy` + `git diff --exit-code go.mod go.sum`
  - `go vet ./...`
  - `go test -race -v -cover ./...`
  - `docker build -t lumistudio-test:local .`
- **API Testing Assets**: `api.http` (VS Code REST Client) and `docs/tools/postman_collection.json` (`DOCUMENTED` as 75 requests).
- **Test Execution in This Session (`VERIFIED`)**: `go test -count=1 ./...` exited with code `0` (all **12** test packages passed; 4 packages have `[no test files]`):
  - `ok` `internal/config` (`1.713s`), `internal/database` (`2.687s`), `internal/handlers` (`11.953s`), `internal/logger` (`1.810s`), `internal/mailer` (`1.689s`), `internal/middleware` (`2.030s`), `internal/models` (`1.432s`), `internal/routes` (`5.040s`), `internal/service` (`1.932s`), `internal/storage` (`6.247s`), `internal/utils` (`1.933s`), `internal/worker` (`2.075s`).
  - `[no test files]`: `cmd/server`, `db`, `internal/repository`, `internal/repository/sqlc`.

---

## 11. Development & Deployment

### Local Development

- Requirements: Go `1.26+`, MySQL `8.0+` (or Docker Desktop).
- Commands:
  - Copy `.env.example` → `.env` and fill in values.
  - Initialize DB + seed RBAC & initial admin: `go run cmd/server/main.go -fresh`
  - Run server: `go run cmd/server/main.go` (or `air` for live reload via `.air.toml`).
  - Run tests: `go test -v -count=1 ./...` / `go test -race ./...`
  - Regenerate SQLC code: `sqlc generate` (uses `sqlc.yaml`).

### Environment Variables (names only — no values)

- **App & Logging**: `PORT`, `APP_ENV`, `LOG_LEVEL`, `LOG_FORMAT`
- **Database**: `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME_MINUTES`, `DB_CONN_MAX_IDLE_TIME_MINUTES`
- **Bootstrap Admin**: `ADMIN_NAME`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`
- **Security & Uploads**: `COOKIE_SECURE`, `COOKIE_DOMAIN`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`
- **JWT**: `JWT_SECRET`, `JWT_ACCESS_TTL_MINUTES`, `JWT_REFRESH_TTL_DAYS`
- **Mailer**: `MAILER_DRIVER`, `FRONTEND_URL`, `RESEND_API_KEY`, `MAIL_FROM`
- **Storage**: `STORAGE_DRIVER`, `S3_BUCKET`, `S3_REGION`, `S3_ENDPOINT`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `S3_PUBLIC_URL`
- **MySQL Container (`.env.mysql.example`)**: `MYSQL_RANDOM_ROOT_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`

### Docker & CI/CD

- **Dockerfile**: Multi-stage build (`golang:1.26-alpine` → `alpine:3.22`), static binary (`-trimpath -ldflags="-s -w"`), non-root `appuser` (UID `10001`), exposes `8080`, creates `/app/uploads`.
- **compose.yaml** (local): Builds local image, starts `mysql:8.4` + `api` on port `8080`, persistent volumes `mysql_data` & `uploads_data`.
- **compose.prod.yaml** (prod): Pulls `ghcr.io/mochammadbagas/lumistudio-go-service:latest`, adds `api` healthcheck hitting `http://127.0.0.1:8080/health/ready` (`interval: 15s`, `retries: 5`, `start_period: 20s`).
- **CI (`.github/workflows/ci.yml`)**: Runs on PR to `develop`/`main` and push to `develop`.
- **CD (`.github/workflows/cd.yml`)**: Runs on push to `main` or tags `v*`. Builds/pushes to GHCR, SSHes to `/opt/lumistudio` on VPS, pulls & restarts `api` (`--no-deps`), polls `/health/ready` up to 60s, prunes unused Docker images.

---

## 12. Known Limitations & Technical Debt

Verified from repository inspection:

1. **README vs actual `go.mod` / code discrepancies**:
   - `README.md` lists `Chi v5.2`, `golang-migrate v4.19`, `httprate v0.15`; `go.mod` actually pins `chi/v5 v5.5.0`, `migrate/v4 v4.20.1`, `httprate v0.16.1`.
   - `README.md` states `-fresh` seeds _"initial taxonomies, roles, permissions, sample articles, and the default super administrator"_; actual `internal/database/seeder.go` seeds **only** RBAC master data (3 roles, 32 permissions, pivots) and the initial `super_admin` user (when `users` is empty).
2. **Health probe log noise filter mismatch (`internal/middleware/logger.go`)**:
   - `isHealthProbe` checks `/health`, `/ready`, `/live`, whereas registered routes are `/health`, `/health/live`, and `/health/ready`. As a result, `/health/live` and `/health/ready` polling requests are **not** skipped from logs.
3. **Single-instance in-memory design**: Permission cache, JWT revocation cutoff, settings/landing caches, and rate limits are all in-memory (`sync.Map`/structs). Horizontal scaling across multiple replicas would require a shared store (e.g., Redis) or DB-backed revocation.
4. **Unused seeded permission**: `users.create` is seeded in `internal/database/seeder.go`, but no `POST /api/v1/admin/users` endpoint exists in `internal/routes/routes.go`.
5. **Ignored errors in RBAC pivot seeding**: `internal/database/seeder.go` discards errors from `INSERT IGNORE INTO role_permissions` (`_, _ = db.Exec(...)`).
6. **Logger IP field**: `middleware.Logger` logs `r.RemoteAddr` directly instead of `middleware.GetClientIP(r)`.
7. **CD does not gate on tests**: `.github/workflows/cd.yml` runs on push to `main` / tag `v*` without running unit tests inside the CD workflow (relying on prior PR CI).
8. **Outdated inline comment in `seeder.go`**: Comment above `adminPerms` omits `landing.*` and `projects.*` which are actually granted in the slice.

---

## 13. Project Status

- **Implemented (`VERIFIED`)**: Complete RESTful backend across Auth/RTR, Users, Admin Users, RBAC, Articles (categories, tags, revisions, SEO aliases, scheduled publisher), Media Library (local + S3/R2), Analytics (privacy-hashed + hourly rollup + 30-day retention), Global Settings & Maintenance Mode, Landing Page CMS (11 sections + 12-root-key public aggregator), Portfolio Projects CMS, Deck Requests (leads + mailer), Docker, and GitHub Actions CI/CD.
- **Not Found**: Frontend application, Redis/distributed cache, `POST /api/v1/admin/users` endpoint.
- **Not Verified in This Session**: Live MySQL integration, external Resend API delivery, live S3/R2 bucket access, production VPS deployment state. (`go test -count=1 ./...` **passed** with exit code `0` across all 12 tested packages.)
