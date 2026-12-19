# Rencana Pengembangan Backend CMS: Landing Page

**Document Type:** Architecture & Implementation Plan (Review Draft)  
**Target Service:** `lumistudio-go-service`  
**Status:** Draft untuk Review (Belum Diimplementasikan)

---

## 1. Ringkasan Eksekutif & Keselarasan Arsitektur

Dokumen ini berisi hasil review terhadap _dummy data_ landing page pada frontend serta rancangan pengembangan backend CMS di `lumistudio-go-service`. Seluruh rancangan diadaptasi **100% mengikuti arsitektur backend yang sudah berjalan saat ini** (`Clean Architecture` dengan `Chi` + `SQLC` + `MySQL` + `ULID` + `RBAC` + `Media/Storage`).

### Standar Arsitektur Backend Saat Ini yang Harus Diikuti:

1. **Identifier Primary Key menggunakan ULID (`CHAR(26)`):**
   - Seluruh tabel utama di `db/migrations/000001_init_schema.up.sql` menggunakan `id CHAR(26) NOT NULL` (Crockford Base32 ULID).
   - ID di-generate di service layer menggunakan `utils.NewULID()` dan divalidasi dengan `utils.IsValidULID()` / `utils.ParseULID()` (`internal/utils/ulid.go`).
   - Untuk identifier URL/frontend yang mudah dibaca manusia (`"legacy-funded-markets"`, `"social-media-management"`), gunakan kolom terpisah **`slug`** (`VARCHAR`, `UNIQUE KEY`) yang dinormalisasi lewat `utils.GenerateSlug()`.
2. **Alur Pengembangan Modul 8 Langkah (`docs/backend/how_to_add_new_module.md`):**
   - `db/migrations/` (SQL DDL `.up.sql` & `.down.sql`, otomatis di-embed oleh `db/embed.go`)
   - `db/queries/` (Raw SQL dengan anotasi SQLC -> `sqlc generate` ke `internal/repository/sqlc/`)
   - `internal/models/` (Domain struct, Input DTO, dan `Validate() error` memakai `utils.ValidationErrors`)
   - `internal/repository/` (Interface + SQLC wrapper, translasi error DB ke sentinel error seperti `ErrNotFound` / `ErrDuplicate`)
   - `internal/service/` (Interface + struct, ULID generation, business rules, cache)
   - `internal/handlers/` (Pemisahan `Public...Handler` dan `Admin...Handler` seperti pada modul `articles` & `article_categories`, memakai `utils.JSON()`, `utils.PaginatedResponse`, `utils.ValidationError()`, `utils.ErrorCode()`)
   - `internal/routes/routes.go` (Public routes langsung di `/api/v1/...`, Admin routes di `/api/v1/admin/...` dengan `middleware.JWTAuthMiddleware` dan `middleware.RequirePermission`)
   - `cmd/server/main.go` (Dependency injection / wiring)
3. **Manajemen Aset Gambar (`media` module):**
   - Tidak menyimpan URL gambar eksternal mentah secara permanen; gunakan relasi `*_media_id CHAR(26)` (FK ke `media.id ON DELETE SET NULL`) dan kembalikan `*_url` hasil _join/resolve_ pada response API (mengikuti pola `featured_image_id` & `featured_image_url` di `models.Article` dan `logo_media_id` & `logo_url` di `models.SiteProfileSetting`).
4. **Konvensi Routing Publik vs Admin (`internal/routes/routes.go`):**
   - Endpoint publik berada langsung di bawah `/api/v1/...` (contoh: `GET /api/v1/articles`, `GET /api/v1/settings/public`).
   - Endpoint CMS admin berada di bawah `/api/v1/admin/...` dengan `middleware.RequirePermission("<permission>", userRepo)`.

---

## 2. Review & Audit Dummy Data Frontend

Berdasarkan JSON _dummy data_ terbaru (`features/landing/landing-content.json`), terdapat **12 root keys** yang sudah terstruktur 1-to-1 per section dan perlu diselaraskan dengan arsitektur backend:

### 2.1. Temuan Utama & Penyesuaian ke Arsitektur Backend

| No  | Temuan pada Dummy Data                                                                                                                                               | Masalah jika Dipakai Langsung                                                                                                                           | Penyesuaian ke Arsitektur Backend Saat Ini                                                                                                                                                                                                                                                                                                                                                                                                             |
| :-- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------ | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | **`id` berupa slug string** (`"legacy-funded-markets"`) dan **`key` pada item nested** (`"expertise"`, `"social-media-management"`, `"projects"`, `"food-beverage"`) | Backend mewajibkan Primary Key `CHAR(26)` ULID untuk tabel relasional.                                                                                  | Entitas tabel relasional (`projects`) memakai **`id` (ULID `CHAR(26)`)** + **`slug` (`VARCHAR` unik)**. Item di dalam JSON `landing_sections` (`about.whyChooseItems`, `servicesSection.cards`, `numbersSection.items`, `clientsSection.groups`) memakai **`key`** string deskriptif.                                                                                                                                                                  |
| 2   | **Atribut layout UI tidak lagi disimpan di JSON** (`servicesSection.cards[]` hanya berisi `key`, `title`, `description`, `imageUrl`)                                 | Menyimpan class UI framework (seperti `spanClass`) di database melanggar pemisahan concern.                                                             | Backend hanya menyimpan `key`, `title`, `description`, `imageUrl`. Penentuan grid/layout sepenuhnya di-handle oleh frontend.                                                                                                                                                                                                                                                                                                                           |
| 3   | **Duplikasi angka statistik** (`"Selected Archive • 675+ Works"`, `numbersSection.items[].figure: "675"`, `"27+ Partner Brands"`)                                    | Rawan tidak sinkron saat admin memperbarui angka di salah satu seksi saja.                                                                              | Pertahankan field copywriting di CMS agar fleksibel, dan beri catatan pada Admin UI (atau tambahkan opsi _auto-count_ dari jumlah `projects` di fase berikutnya).                                                                                                                                                                                                                                                                                      |
| 4   | **URL gambar eksternal & string kosong** (Unsplash, Wikimedia, Google Storage, `logoUrl: null`)                                                                      | Aset tidak dikelola di storage lokal/S3 backend dan berisiko broken link.                                                                               | Gunakan **Direct Upload** ke `storage.Storage` (pola seperti avatar/settings asset) untuk aset di `landing_sections` (`mascot`, `founder photo`, `credentials[].logoUrl`, `numbersSection.ambientImages[]` slot `1..2`, `servicesSection.cards[].imageUrl`, `clientsSection.groups[].brands[].logoUrl` nullable), dan gunakan **Media Library** (`*_media_id` FK ke `media.id`) khusus untuk `projects` (`banner_media_id`, `mobile_banner_media_id`). |
| 5   | **Overlap dengan modul `settings` yang sudah ada** (`site_profile`, `social_links`, `feature_flags`)                                                                 | `settings` sudah menyimpan `site_name`, `description`, `footer_text`, `instagram`, `linkedin`, `email`, serta `feature_flags.projects_section_enabled`. | Gunakan `settings` untuk konfigurasi global/teknis & kontak utama, sedangkan konten spesifik blok landing page disimpan di `landing_sections`. Endpoint `GET /api/v1/landing` menghormati `feature_flags.projects_section_enabled` dari `SettingService`.                                                                                                                                                                                              |
| 6   | **Data proyek (`featuredProjects`) vs konten statis (`servicesSection`, `clientsSection`, `footerSection`)**                                                         | Hanya portofolio (`projects`) yang memerlukan halaman detail tersendiri, pagination publik, dan relasi media library.                                   | Pisahkan hanya `projects` (dan `deck_requests`) sebagai tabel relasional tersendiri tanpa FK `client_id`. Seluruh section lain dikelola sebagai JSON 1-to-1 per section di `landing_sections`.                                                                                                                                                                                                                                                         |
| 7   | **Struktur `numbersSection.ambientImages` sebagai array terurut (`slot` `1..2`)**                                                                                    | — (Sudah idiomatis sebagai array `{ slot, url, alt }` di dalam `numbersSection`).                                                                       | Simpan langsung di `landing_sections` (`numbers_section.ambientImages`) sebagai array objek terurut dengan `slot` (`"1"`, `"2"`), `url` (direct upload per slot ke `storage.Storage`), dan `alt`.                                                                                                                                                                                                                                                      |
| 8   | **Belum ada kontrol visibilitas & urutan**                                                                                                                           | Tidak ada cara menyembunyikan item draft atau mengatur urutan tampil dari CMS.                                                                          | Tambahkan `sort_order INT NOT NULL DEFAULT 0` dan `status ENUM('draft','published','archived')` pada tabel `projects`. Urutan item nested di `landing_sections` (`cards`, `items`, `steps`, `groups`, `columns`) mengikuti urutan array-nya.                                                                                                                                                                                                           |

---

## 3. Pemetaan Lengkap Dummy Data ke Arsitektur Backend

| Dummy Data Key     | Strategi Penyimpanan                  | Tabel / Section Key                                                          | Identifier & Relasi Media                                                                                                                                                                                     |
| :----------------- | :------------------------------------ | :--------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `hero`             | Singleton Section                     | `landing_sections` (`section_key = 'hero'`)                                  | `mascotImageUrl` (direct upload via `storage.Storage`, pola seperti avatar/settings asset; tidak masuk `media` library) + `mascotAlt`                                                                         |
| `about`            | Singleton Section                     | `landing_sections` (`section_key = 'about'`)                                 | `mascotImageUrl` (direct upload via `storage.Storage`), `mascotAlt`, `pillarsHeading`, dan nested `whyChooseItems[]` (`{ key, title, description, icon }` dengan allowlist `icon`)                            |
| `founderProfile`   | Singleton Section                     | `landing_sections` (`section_key = 'founder_profile'`)                       | `photoUrl` & `credentials[].logoUrl` (direct upload via `storage.Storage`, pola seperti avatar); tiap credential memiliki `title`, `subtitle`, `issuedAt`, `logoUrl`                                          |
| `servicesSection`  | Singleton Section                     | `landing_sections` (`section_key = 'services_section'`)                      | Memuat `eyebrow`, `title`, `subtitle`, dan nested `cards[]` (`{ key, title, description, imageUrl }`; `imageUrl` direct upload per `key` via `storage.Storage`)                                               |
| `numbersSection`   | Singleton Section                     | `landing_sections` (`section_key = 'numbers_section'`)                       | Memuat `eyebrow`, `title`, nested `items[]` (`{ key, figure, suffix, label, sublabel }`), serta nested `ambientImages[]` (`{ slot, url, alt }`, `url` direct upload per slot `1..2` via `storage.Storage`)    |
| `workflowSection`  | Singleton Section                     | `landing_sections` (`section_key = 'workflow_section'`)                      | Memuat `eyebrow`, `title`, dan nested `steps[]` (`{ number, title, subtitle, description, align }`)                                                                                                           |
| `projectsSection`  | Singleton Section                     | `landing_sections` (`section_key = 'projects_section'`)                      | Memuat copywriting seksi proyek serta `archiveSpecs` (`[{ label, value }]`)                                                                                                                                   |
| `featuredProjects` | **Tabel Relasional**                  | `projects`                                                                   | `id` (ULID), `slug`, `banner_media_id` & `mobile_banner_media_id` -> `media.id`                                                                                                                               |
| `deckSection`      | Singleton Section + Direct Upload PDF | `landing_sections` (`section_key = 'deck_section'`)                          | Memuat copywriting & konfigurasi form `deckSection` + field internal `deckFileUrl` (direct upload PDF ke `storage.Storage`, **tidak** diekspos di `GET /api/v1/landing` agar tetap privat)                    |
| `clientsSection`   | Singleton Section                     | `landing_sections` (`section_key = 'clients_section'`)                       | Memuat `eyebrow`, `title`, `subtitle`, `partnerCountLabel`, dan nested `groups[]` (`{ key, category, brands: [{ key, name, tag, logoUrl }] }`; `logoUrl` direct upload per `groupKey` & `brandKey`, nullable) |
| `ctaSection`       | Singleton Section + `settings`        | `landing_sections` (`section_key = 'cta_section'`) + `settings.social_links` | `cta_section` menyimpan copywriting (`eyebrow`, `headlinePrefix`, `headlineHighlight`, `headlineSuffix`, `description`, `primaryCtaLabel`); `email` diambil dari `settings.social_links.email`                |
| `footerSection`    | **`settings` + Singleton Section**    | `settings` (`site_profile`) + `landing_sections` (`footer_section`)          | `summary` & `copyright` diambil dari `settings.site_profile` (`description` & `footer_text`), sedangkan `columns[]` disimpan di `landing_sections` (`footer_section`) lalu digabungkan oleh aggregator        |

> **Mengapa `landing_sections` dibuat terpisah dari `settings`, tetapi tetap terintegrasi (_Single Source of Truth_)?**  
> Tabel `settings` saat ini dipakai untuk identitas global lintas halaman (`site_profile`, `seo_defaults`, `social_links`), middleware (`MaintenanceMode`), dan `feature_flags`. Dengan memisahkan `landing_sections` untuk blok konten khusus landing page, kita tetap menjaga `settings` sebagai **Single Source of Truth** untuk `footerSection` (`site_profile.description` & `site_profile.footer_text`), kontak `email` & URL sosmed (`social_links`, termasuk penambahan opsional `whatsapp`), serta visibilitas proyek (`feature_flags.projects_section_enabled`). Admin cukup mengubah copyright, logo, email, dan sosmed di satu tempat (menu Settings).

---

## 4. Rancangan Skema Database (MySQL Migration `000002` – `000004`)

Seluruh tabel mengikuti konvensi `000001_init_schema.up.sql`: `CHAR(26)` ULID, `ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, serta `DATETIME` UTC.

### 4.1. `landing_sections` (Migration `000002`)

Meniru pola tabel `settings` untuk menyimpan seluruh blok konten statis/terstruktur landing page secara **1-to-1 per section** (`hero`, `about`, `founder_profile`, `services_section`, `numbers_section`, `workflow_section`, `projects_section`, `deck_section`, `clients_section`, `cta_section`, `footer_section`).

- `id CHAR(26) NOT NULL` (PK, ULID)
- `section_key VARCHAR(64) NOT NULL` (`UNIQUE KEY uq_landing_sections_key`)
- `section_value JSON NOT NULL`
- `updated_by CHAR(26) NULL` (FK ke `users.id` ON DELETE SET NULL)
- `created_at DATETIME NOT NULL`
- `updated_at DATETIME NOT NULL`

### 4.2. `projects` (Migration `000003`)

- `id CHAR(26) NOT NULL` (PK, ULID)
- `slug VARCHAR(150) NOT NULL` (`UNIQUE KEY uq_projects_slug`)
- `name VARCHAR(180) NOT NULL`
- `tagline VARCHAR(300) NOT NULL`
- `category VARCHAR(150) NOT NULL`
- `year VARCHAR(10) NOT NULL`
- `summary TEXT NOT NULL`
- `challenge TEXT NOT NULL`
- `solution TEXT NOT NULL`
- `deliverables JSON NOT NULL` _(array of strings)_
- `metrics JSON NOT NULL` _(array of `{ "label": string, "value": string }`)_
- `banner_media_id CHAR(26) NULL` (FK ke `media.id` ON DELETE SET NULL)
- `mobile_banner_media_id CHAR(26) NULL` (FK ke `media.id` ON DELETE SET NULL)
- `is_featured BOOLEAN NOT NULL DEFAULT FALSE`
- `status ENUM('draft', 'published', 'archived') NOT NULL DEFAULT 'draft'`
- `sort_order INT NOT NULL DEFAULT 0`
- `created_at DATETIME NOT NULL`
- `updated_at DATETIME NOT NULL`
- Index: `idx_projects_status_featured_sort (status, is_featured, sort_order)`

### 4.3. `deck_requests` (Migration `000004`)

Menyimpan data lead yang meminta akses Private Portfolio Deck melalui form `"Request Full Deck"`.

- `id CHAR(26) NOT NULL` (PK, ULID)
- `name VARCHAR(120) NOT NULL`
- `email VARCHAR(255) NOT NULL`
- `company VARCHAR(150) NOT NULL DEFAULT ''`
- `timeline VARCHAR(100) NOT NULL DEFAULT ''` _(dipilih dari `deckSection.timelineOptions`)_
- `email_status ENUM('sent', 'failed') NOT NULL DEFAULT 'sent'`
- `ip_address VARCHAR(45) NULL`
- `created_at DATETIME NOT NULL`
- Index: `idx_deck_requests_email (email)`, `idx_deck_requests_created (created_at)`

> **Proteksi Penghapusan Media (`MediaRepository.IsInUse`):**  
> Saat ini `MediaRepository.IsInUse` mengecek pemakaian media di `articles`. Nantinya query/method ini cukup diperluas untuk mengecek `projects.banner_media_id` dan `projects.mobile_banner_media_id`. _(Aset `hero.mascotImageUrl`, `about.mascotImageUrl`, `founderProfile.photoUrl`, `credentials[].logoUrl`, `numbersSection.ambientImages[].url`, `deckSection.deckFileUrl`, `servicesSection.cards[].imageUrl`, dan `clientsSection.groups[].brands[].logoUrl` memakai direct upload ke `storage.Storage` seperti avatar/settings asset sehingga tidak masuk tabel `media` dan file lamanya otomatis dibersihkan saat diganti/dihapus.)_

---

## 5. Rancangan Kontrak API (Sesuai `internal/routes/routes.go`)

Seluruh response menggunakan helper standar `utils.JSON()`, `utils.PaginatedResponse`, `utils.ValidationError()`, dan `utils.ErrorCode()`.

### 5.1. Public Endpoints (`/api/v1/...`)

1. **`GET /api/v1/landing`** (`publicLandingHandler.Get`)
   - Mengembalikan seluruh payload landing page dalam **1 request** agar frontend cepat dan minim _waterfall_.
   - Menggunakan _in-memory cache_ (`sync.RWMutex` + TTL 30 detik, sama persis dengan `SettingService`) dan otomatis di-invalidate saat Admin mengubah data `landing_sections` atau `projects`.
   - Jika `feature_flags.projects_section_enabled == false`, `featuredProjects` dikembalikan sebagai array kosong `[]`.
   - **Struktur Response:** Mengembalikan **12 root keys** yang persis sama dengan `features/landing/landing-content.json` (`hero`, `about`, `founderProfile`, `servicesSection`, `numbersSection`, `workflowSection`, `projectsSection`, `featuredProjects`, `deckSection`, `clientsSection`, `ctaSection`, `footerSection`), dengan `id` (ULID) dan `slug` pada `featuredProjects`, serta `key` pada item `about.whyChooseItems`, `servicesSection.cards`, `numbersSection.items`, dan `clientsSection.groups`. _(Catatan keamanan: `deckFileUrl` pada `deckSection` sengaja tidak dikembalikan di endpoint publik ini, melainkan hanya dikirim melalui email setelah visitor submit form.)_

2. **`GET /api/v1/projects`** (`publicProjectHandler.List`)
   - Mendukung pagination standar (`page`, `limit`), filter `featured=true|false`, `category`, dan `search`.
   - Hanya mengembalikan project dengan `status = 'published'`.

3. **`GET /api/v1/projects/{slug}`** (`publicProjectHandler.Get`)
   - Mengembalikan detail lengkap project berdasarkan `slug` untuk halaman detail portofolio.

4. **`POST /api/v1/deck-requests`** (`publicDeckRequestHandler.Create`)
   - Rate-limited per IP (menggunakan pola `httprate.LimitBy` seperti `authLimiter` / `analyticsLimiter`).
   - Memvalidasi input form (`name`, `email`, `company`, `timeline`), menyimpan lead ke tabel `deck_requests`, lalu mengirim email ke visitor berisi **link download PDF** (`deckFileUrl`) via `mailer` serta mengirim email notifikasi lead baru ke tim studio (dengan batas timeout context yang jelas dan fallback `email_status = 'failed'` bila pengiriman gagal agar data lead tetap tersimpan).

### 5.2. Admin CMS Endpoints (`/api/v1/admin/...`)

Dilindungi `middleware.JWTAuthMiddleware(cfg.JWTSecret)` dan `middleware.RequirePermission(..., userRepo)`.

#### A. Landing Sections (`adminLandingHandler`)

- `GET /api/v1/admin/landing/sections` (`landing.read`) — Mengembalikan semua section (beserta default fallback jika row DB belum ada, seperti `SettingService.ListAdmin`).
- `GET /api/v1/admin/landing/sections/{key}` (`landing.read`)
- `PUT /api/v1/admin/landing/sections/{key}` (`landing.manage`) — Validasi ketat per `section_key` lalu upsert ke `landing_sections`.
- `POST /api/v1/admin/landing/hero/mascot` (`landing.manage`) — Direct upload gambar mascot (`multipart/form-data`, field `file`) langsung ke `storage.Storage` (pola sama seperti `/api/v1/users/avatar` & `/api/v1/admin/settings/assets/{slot}`), otomatis menghapus file lama & meng-update `mascotImageUrl` pada section `hero`.
- `DELETE /api/v1/admin/landing/hero/mascot` (`landing.manage`) — Menghapus file mascot dari `storage.Storage` dan mengosongkan `mascotImageUrl` pada section `hero`.
- `POST /api/v1/admin/landing/about/mascot` (`landing.manage`) — Direct upload gambar mascot/visual section `about` (`multipart/form-data`, field `file`) langsung ke `storage.Storage` & meng-update `mascotImageUrl` pada `about`.
- `DELETE /api/v1/admin/landing/about/mascot` (`landing.manage`) — Menghapus file mascot section `about` dari `storage.Storage` dan mengosongkan `mascotImageUrl`.
- `POST /api/v1/admin/landing/founder/photo` (`landing.manage`) — Direct upload foto founder (`multipart/form-data`, field `file`) langsung ke `storage.Storage` & meng-update `photoUrl` pada `founder_profile`.
- `DELETE /api/v1/admin/landing/founder/photo` (`landing.manage`) — Menghapus foto founder dari `storage.Storage` dan mengosongkan `photoUrl`.
- `POST /api/v1/admin/landing/founder/credentials/{index}/logo` (`landing.manage`) — Direct upload logo credential (`multipart/form-data`, field `file`) ke `storage.Storage` & meng-update `credentials[index].logoUrl` pada `founder_profile`.
- `DELETE /api/v1/admin/landing/founder/credentials/{index}/logo` (`landing.manage`) — Menghapus logo credential pada index terkait dari `storage.Storage` dan mengosongkan `logoUrl`.
- `POST /api/v1/admin/landing/ambient/{slot}` (`landing.manage`) — Direct upload gambar ambient per slot (`1`, `2`) ke `storage.Storage` & meng-update `url` pada `numbers_section.ambientImages`.
- `DELETE /api/v1/admin/landing/ambient/{slot}` (`landing.manage`) — Menghapus gambar ambient pada slot `1..2` dari `storage.Storage` dan mengosongkan `url` pada `numbers_section.ambientImages`.
- `POST /api/v1/admin/landing/services/cards/{key}/image` (`landing.manage`) — Direct upload gambar cover card layanan berdasarkan `key` (`multipart/form-data`, field `file`) ke `storage.Storage` & meng-update `imageUrl` pada `services_section.cards`.
- `DELETE /api/v1/admin/landing/services/cards/{key}/image` (`landing.manage`) — Menghapus gambar cover card layanan pada `key` terkait dari `storage.Storage` dan mengosongkan `imageUrl`.
- `POST /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo` (`landing.manage`) — Direct upload logo brand client berdasarkan `groupKey` & `brandKey` (`multipart/form-data`, field `file`) ke `storage.Storage` & meng-update `logoUrl` pada `clients_section.groups`.
- `DELETE /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo` (`landing.manage`) — Menghapus logo brand client pada `groupKey` & `brandKey` terkait dari `storage.Storage` dan mengosongkan `logoUrl`.
- `POST /api/v1/admin/landing/deck/file` (`landing.manage`) — Direct upload file PDF Portfolio Deck (`multipart/form-data`, field `file`, format `.pdf`) ke `storage.Storage` & meng-update `deckFileUrl` pada `deck_section` (file lama otomatis terhapus).
- `DELETE /api/v1/admin/landing/deck/file` (`landing.manage`) — Menghapus file PDF Portfolio Deck dari `storage.Storage` dan mengosongkan `deckFileUrl`.

#### B. Projects (`adminProjectHandler`)

- `GET /api/v1/admin/projects` (`projects.read`)
- `POST /api/v1/admin/projects` (`projects.create`)
- `GET /api/v1/admin/projects/{id}` (`projects.read`)
- `PUT /api/v1/admin/projects/{id}` (`projects.update`)
- `DELETE /api/v1/admin/projects/{id}` (`projects.delete`)
- `PUT /api/v1/admin/projects/reorder` (`projects.update`) — Batch update `sort_order` berdasarkan array ULID `ids` di dalam transaksi database (`sql.Tx`).

#### C. Deck Requests / Leads (`adminDeckRequestHandler`)

- `GET /api/v1/admin/deck-requests` (`landing.read`) — Daftar lead pengunduh Portfolio Deck dengan pagination & filter (`search`, `email_status`).

---

## 6. RBAC Permissions & Aturan Validasi

### 6.1. Penambahan Permissions di `internal/database/seeder.go`

- `landing.read`, `landing.manage`
- `projects.read`, `projects.create`, `projects.update`, `projects.delete`

### 6.2. Aturan Validasi Model (`Validate() error`)

Menggunakan `utils.ValidationErrors` dan helper `utils.IsValidULID()`:

- Semua `*_media_id` opsional harus valid ULID (26 karakter) dan diverifikasi ada di tabel `media` pada service layer.
- `about.whyChooseItems[].icon` divalidasi dengan allowlist (`shield-check`, `dollar-sign`, `wand-sparkles`, `sparkles`, `target`, `zap`, dll.).
- `servicesSection.cards[]` divalidasi agar memiliki `key`, `title`, dan `description` yang non-kosong serta `key` unik.
- `clientsSection.groups[]` divalidasi agar memiliki `key`, `category`, dan `brands[]` dengan tiap brand memiliki `key`, `name`, dan `tag` yang non-kosong.
- `workflowSection.steps[].align` divalidasi enum (`left`, `right`).
- `projects.status` divalidasi enum (`draft`, `published`, `archived`).
- `footerSection.columns[].links[].href` divalidasi agar hanya menerima anchor `#...`, path `/...`, atau URL `http`/`https` yang valid.
- `ctaSection.email` divalidasi menggunakan `mail.ParseAddress`.

### 6.3. Standar Reliabilitas & Transaksi (Production Hardening)

- **Transaksi Atomik pada Batch Reorder (`sql.Tx`):** Operasi `PUT /api/v1/admin/projects/reorder` wajib dijalankan di dalam database transaction (`sql.Tx`) dengan validasi kelengkapan/eksistensi `ids`, sehingga urutan `sort_order` tidak pernah berubah setengah jalan jika terjadi error.
- **Timeout & Error Handling Pengiriman Email (`POST /api/v1/deck-requests`):** Proses pengiriman email ke visitor dan notifikasi ke admin via `mailer` wajib menggunakan `context.WithTimeout` yang terukur. Lead harus tetap tersimpan di `deck_requests` terlebih dahulu; apabila SMTP/Resend gagal atau timeout, catat log error dan update `email_status = 'failed'` agar data lead tidak hilang dan dapat ditindaklanjuti melalui `GET /api/v1/admin/deck-requests`.

---

## 7. Strategi Eksekusi & Rencana Git Branching

### 7.1. Mengapa Vertical Slice per Modul CMS (Bukan Horizontal per Layer)?

Daripada mengerjakan seluruh database dulu baru seluruh service lalu seluruh handler (_horizontal slicing_), pendekatan yang lebih efektif untuk `lumistudio-go-service` adalah **Vertical Slice per Modul CMS** (1 branch = 1 modul utuh dari migrasi DB sampai handler & unit test):

- **Setiap PR langsung _shippable_ & bisa dites end-to-end:** Tidak ada kode setengah jadi (tabel ada tapi endpoint belum ada).
- **Frontend bisa mulai integrasi lebih cepat:** Begitu 1 modul CMS di-merge ke `develop`, tim frontend bisa langsung membangun halaman admin-nya secara paralel.
- **Isolasi konflik & rollback mudah:** Perubahan `sqlc`, `models`, `repository`, `service`, dan `handlers` terfokus per domain.
- **Urutan dependensi minimal:** `projects` berdiri independen tanpa ketergantungan FK ke tabel lain, sehingga `feat/cms-landing-sections` dan `feat/cms-projects` dapat dikerjakan secara berurutan atau paralel, lalu ditutup dengan `feat/public-landing-aggregator` setelah seluruh sumber data siap.

---

### 7.2. Peta Alur Branch (`develop` → `feat/*` → `develop` → `main`)

```text
develop
 ├── feat/cms-landing-sections     (Migration 000002 + Admin Landing Sections CRUD & Direct Uploads + Seeder)
 ├── feat/cms-projects             (Migration 000003 + Projects Admin CRUD, Reorder & Public /projects)
 ├── feat/public-landing-aggregator (GET /api/v1/landing + In-Memory Cache + API Docs & Postman)
 └── feat/cms-deck-requests        (Migration 000004 + Form Request Full Deck + Mailer Link PDF + Admin Leads)
```

---

### 7.3. Rincian Pekerjaan per Git Branch

#### Branch 1: `feat/cms-landing-sections`

- **Base:** `develop`
- **Scope:** Fondasi konten singleton landing page 1-to-1 per section (`hero`, `about`, `founder_profile`, `services_section`, `numbers_section`, `workflow_section`, `projects_section`, `deck_section`, `clients_section`, `cta_section`, `footer_section`).
- **Deliverables:**
  - Migration `000002_create_landing_sections.up.sql` & `.down.sql`.
  - SQLC queries `db/queries/landing_sections.sql` + `sqlc generate`.
  - Model & validasi per `section_key` di `internal/models/landing_section.go`.
  - Tambahan field opsional `whatsapp` pada `SocialLinksSetting` di `internal/models/setting.go` agar kontak WA terpusat di `settings`.
  - Repository, Service, `AdminLandingHandler` (`GET /api/v1/admin/landing/sections`, `GET/PUT /api/v1/admin/landing/sections/{key}`, serta `POST/DELETE` direct upload untuk `/hero/mascot`, `/about/mascot`, `/founder/photo`, `/founder/credentials/{index}/logo`, `/ambient/{slot}`, `/services/cards/{key}/image`, `/clients/groups/{groupKey}/brands/{brandKey}/logo`, dan `/deck/file`).
  - RBAC permissions (`landing.read`, `landing.manage`) & seeder awal dari dummy data.
  - Unit tests (model validation, service, handler).

#### Branch 2: `feat/cms-projects`

- **Base:** `develop`
- **Scope:** Modul CRUD Portofolio/Studi Kasus (`featuredProjects`) beserta endpoint publik daftar & detail project.
- **Deliverables:**
  - Migration `000003_create_projects.up.sql` & `.down.sql` (tanpa kolom `client_id`).
  - SQLC queries `db/queries/projects.sql` + `sqlc generate`.
  - Model, Repository, Service, `AdminProjectHandler` (CRUD + `/reorder`) & `PublicProjectHandler` (`GET /api/v1/projects`, `GET /api/v1/projects/{slug}`).
  - RBAC permissions (`projects.read`, `projects.create`, `projects.update`, `projects.delete`) & seeder 3 featured projects awal.
  - Perluasan `MediaRepository.IsInUse` untuk `banner_media_id` & `mobile_banner_media_id`.
  - Unit tests.

#### Branch 3: `feat/public-landing-aggregator`

- **Base:** `develop` (setelah Branch 1–2 di-merge)
- **Scope:** Endpoint publik terpadu `GET /api/v1/landing`, caching, invalidasi cache otomatis, dan pembaruan dokumentasi API.
- **Deliverables:**
  - `LandingAggregatorService` (menggabungkan `landing_sections`, `projects`, serta `SettingService` untuk menyuntikkan `site_profile` -> `footerSection`, `social_links` -> `ctaSection.email`, dan `feature_flags.projects_section_enabled`).
  - _In-memory cache_ (`sync.RWMutex` + TTL 30 detik) dan hook invalidasi cache setiap kali ada mutasi di modul admin CMS (`landing_sections` dan `projects`).
  - `PublicLandingHandler` (`GET /api/v1/landing`).
  - Update `docs/frontend/api_contracts.md`, `docs/overview/data_dictionary.md`, dan `tools/postman_collection.json`.
  - Integration/handler tests untuk payload lengkap & cache invalidation.

#### Branch 4: `feat/cms-deck-requests`

- **Base:** `develop`
- **Scope:** Menangani form `"Request Full Deck"` pada `deckSection` — menyimpan lead, mengirim link download PDF ke email visitor, dan mengirim notifikasi ke admin studio.
- **Deliverables:**
  - Migration `000004_create_deck_requests.up.sql` & `.down.sql`.
  - SQLC queries `db/queries/deck_requests.sql` + `sqlc generate`.
  - Endpoint `POST /api/v1/deck-requests` (rate-limited) + pengiriman email link download PDF ke visitor & notifikasi ke studio via `mailer`.
  - Endpoint admin `GET /api/v1/admin/deck-requests` (`landing.read`) untuk melihat daftar lead.
  - Unit tests.

---

### 7.4. Langkah Pasca-Merge (Frontend & Media)

Setelah Branch 1–4 masuk ke `develop` dan siap rilis ke `main`:

1. Upload aset gambar asli melalui `POST /api/v1/admin/media` untuk menggantikan URL Unsplash/eksternal pada seeder.
2. Sambungkan frontend landing page ke `GET /api/v1/landing` dan halaman portofolio ke `GET /api/v1/projects`.
