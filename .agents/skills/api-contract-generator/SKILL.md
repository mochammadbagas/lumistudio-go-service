---
name: api-contract-generator
description: Extracts, designs, and validates API contracts including routes, methods, request/response schemas, authentication, authorization, errors, pagination, and versioning.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: api
  scope: backend-frontend-fullstack
---

# api-contract-generator

## Tujuan

Menghasilkan atau memvalidasi kontrak API yang konsisten antara implementasi, dokumentasi, dan consumer.

## Kapan digunakan

Aktifkan skill ini ketika pengguna meminta pekerjaan yang sesuai dengan deskripsi skill. Skill ini mendukung backend, frontend, full-stack, monolith, modular monolith, microservices, library, SDK, dan tooling. Sesuaikan pemeriksaan dengan jenis repository yang ditemukan; jangan memaksakan checklist yang tidak relevan.

## Prinsip kerja

- Gunakan repository dan artefak aktual sebagai sumber utama untuk klaim tentang implementasi.
- Baca `PROJECT_CONTEXT.md` dan dokumentasi terkait bila tersedia, lalu cocokkan dengan kondisi repository terkini.
- Dahulukan instruksi eksplisit pengguna, batasan scope, dan aturan repository.
- Pisahkan fakta terverifikasi, informasi dokumentasi, inferensi, dan hal yang belum dapat diverifikasi.
- Jangan menampilkan secrets, tokens, passwords, private keys, atau data pribadi. Redact bukti sensitif.
- Jangan mengarang file, endpoint, command, test, hasil, atau kemampuan tooling.
- Hindari perubahan yang tidak diperlukan dan jangan memperluas scope tanpa alasan.
- Bila informasi penting tidak tersedia, nyatakan asumsi atau ajukan satu pertanyaan klarifikasi yang paling penting.

## Workflow

### 1. DISCOVER
<<<<<<< HEAD

Inventarisasi route definitions, handlers, middleware, schemas/DTOs, validation, serialization, tests, and existing OpenAPI or API documentation.

### 2. EXTRACT

Untuk setiap endpoint, catat method, path, purpose, auth requirements, permissions, path/query/header/body parameters, response schema, status codes, error format, and side effects.

### 3. MODEL

Definisikan schema dan reusable components, naming, nullable/optional semantics, pagination/filter/sort, idempotency, rate limits, and versioning only where applicable.

### 4. GENERATE

Buat atau perbarui OpenAPI/contract docs sesuai format yang diminta. Jangan mengubah runtime implementation hanya agar cocok dengan dokumen tanpa persetujuan.

### 5. VALIDATE

=======
Inventarisasi route definitions, handlers, middleware, schemas/DTOs, validation, serialization, tests, and existing OpenAPI or API documentation.

### 2. EXTRACT
Untuk setiap endpoint, catat method, path, purpose, auth requirements, permissions, path/query/header/body parameters, response schema, status codes, error format, and side effects.

### 3. MODEL
Definisikan schema dan reusable components, naming, nullable/optional semantics, pagination/filter/sort, idempotency, rate limits, and versioning only where applicable.

### 4. GENERATE
Buat atau perbarui OpenAPI/contract docs sesuai format yang diminta. Jangan mengubah runtime implementation hanya agar cocok dengan dokumen tanpa persetujuan.

### 5. VALIDATE
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Bandingkan kontrak dengan implementation dan tests. Jalankan schema validation or contract tests bila tooling tersedia; catat mismatch dan unsupported details.

## Aturan khusus

- Jangan mengarang endpoint atau response fields.
- Bedakan observed behavior dari intended behavior bila keduanya berbeda.
- Jangan menganggap semua endpoint memerlukan auth atau semua role punya akses sama.
- Catat status code dan error behavior yang benar-benar didukung.
- Jangan membuat breaking contract changes tanpa versioning/migration plan.
- Jangan memasukkan real tokens, personal data, or secrets into examples.
- Pastikan generated examples valid terhadap schema yang dinyatakan.

## Format output

- Endpoint inventory
- Contract specification
- Auth/permission matrix
- Request/response schemas
- Error and pagination conventions
- Implementation mismatches
- Validation results

## Pelaporan status

Gunakan status berikut secara konsisten:
<<<<<<< HEAD

=======
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
- `PASS`: pemeriksaan berhasil dan ada bukti.
- `FAIL`: pemeriksaan dijalankan dan gagal.
- `BLOCKED`: tidak dapat dilanjutkan karena prasyarat, izin, atau environment.
- `NOT VERIFIED`: tidak ada bukti yang cukup untuk menyimpulkan.
- `NOT APPLICABLE`: pemeriksaan memang tidak relevan terhadap scope.

Jangan menyamakan `NOT VERIFIED` dengan `PASS`.

## Batas perubahan dan persetujuan

Secara default, analisis dan rekomendasi tidak memberikan izin untuk mengubah repository atau environment. Sebelum perubahan yang berisiko, destruktif, luas, memengaruhi kontrak publik, database, secrets, remote Git, atau production, jelaskan dampaknya dan tunggu persetujuan eksplisit. Setelah perubahan yang diizinkan, tampilkan ringkasan file yang berubah dan hasil verifikasi.

## Penyelesaian

Akhiri dengan ringkasan hasil, prioritas tindakan berikutnya, keterbatasan verifikasi, dan konfirmasi apakah ada file atau environment yang diubah. Jangan menyatakan pekerjaan selesai bila masih ada item penting berstatus `FAIL`, `BLOCKED`, atau `NOT VERIFIED`.
