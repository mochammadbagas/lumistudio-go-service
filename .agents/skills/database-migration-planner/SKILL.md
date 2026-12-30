---
name: database-migration-planner
description: Plans and validates database schema and data migrations, including compatibility, deployment ordering, backfills, rollback or forward recovery, and data integrity.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: database
  scope: backend-frontend-fullstack
---

# database-migration-planner

## Tujuan

Merancang perubahan database dan data secara aman, termasuk urutan deployment, kompatibilitas aplikasi, backfill, rollback, dan verifikasi integritas.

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

### 1. DISCOVERY
<<<<<<< HEAD

Identifikasi database engine/version, schema, migration tooling, current migration history, application versions, data volume assumptions, and deployment topology.

### 2. IMPACT

Analisis perubahan tabel, kolom, index, constraints, foreign keys, data transformations, locks, query plans, and compatibility with old/new application versions.

### 3. PLAN

Buat migration plan: expand/contract bila diperlukan, preconditions, ordering, batching, transaction behavior, backfill, validation queries, rollback or forward-fix, and downtime expectations.

### 4. IMPLEMENT

Buat migration files hanya setelah disetujui. Pastikan migration repeatability/ordering sesuai tool dan jangan mengubah migration yang sudah diterapkan kecuali proses repository memang mengizinkan.

### 5. VERIFY

=======
Identifikasi database engine/version, schema, migration tooling, current migration history, application versions, data volume assumptions, and deployment topology.

### 2. IMPACT
Analisis perubahan tabel, kolom, index, constraints, foreign keys, data transformations, locks, query plans, and compatibility with old/new application versions.

### 3. PLAN
Buat migration plan: expand/contract bila diperlukan, preconditions, ordering, batching, transaction behavior, backfill, validation queries, rollback or forward-fix, and downtime expectations.

### 4. IMPLEMENT
Buat migration files hanya setelah disetujui. Pastikan migration repeatability/ordering sesuai tool dan jangan mengubah migration yang sudah diterapkan kecuali proses repository memang mengizinkan.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Uji pada disposable/test database, validasi schema dan data, periksa aplikasi sebelum/sesudah migration, serta dokumentasikan hasil dan recovery procedure.

## Aturan khusus

- Jangan menjalankan migration terhadap production tanpa persetujuan eksplisit.
- Jangan menganggap rollback aman untuk perubahan data yang lossy.
- Jangan menghapus atau mengubah migration historis yang sudah diterapkan tanpa strategi yang disetujui.
- Untuk tabel besar, evaluasi lock duration, batching, index build, and replication impact.
- Jangan mengasumsikan data shape; periksa constraints, nullability, defaults, and existing records.
- Jangan menggunakan production data dalam test tanpa sanitization and authorization.
- Selalu bedakan schema rollback dari data recovery.

## Format output

- Current schema/migration profile
- Change impact analysis
- Migration sequence
- Compatibility and downtime assessment
- Rollback/forward recovery plan
- Validation queries and test plan
- Execution status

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
