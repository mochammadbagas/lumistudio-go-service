---
name: deployment-workflow-generator
description: Designs and validates repeatable deployment workflows, CI/CD pipelines, environment configuration, release sequencing, rollback, and operational checks.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: deployment
  scope: backend-frontend-fullstack
---

# deployment-workflow-generator

## Tujuan

Merancang dan memvalidasi alur deployment yang repeatable, aman, dan sesuai topologi proyek.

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

Petakan runtime, build process, artifact/image, environments, secrets, database, storage, network, domains, CI provider, and current deployment method.

### 2. DESIGN

Rancang pipeline stages: checkout, dependency install, tests, security checks, build, artifact publish, deploy, migration, health checks, smoke tests, and notification.

### 3. SAFETY

Definisikan permissions, least privilege, secret handling, concurrency controls, approvals, environment protection, immutable artifacts, and failure behavior.

### 4. IMPLEMENT

Buat atau ubah workflow/config hanya sesuai scope yang disetujui. Hindari hardcoded secrets dan destructive defaults.

### 5. VERIFY

=======
Petakan runtime, build process, artifact/image, environments, secrets, database, storage, network, domains, CI provider, and current deployment method.

### 2. DESIGN
Rancang pipeline stages: checkout, dependency install, tests, security checks, build, artifact publish, deploy, migration, health checks, smoke tests, and notification.

### 3. SAFETY
Definisikan permissions, least privilege, secret handling, concurrency controls, approvals, environment protection, immutable artifacts, and failure behavior.

### 4. IMPLEMENT
Buat atau ubah workflow/config hanya sesuai scope yang disetujui. Hindari hardcoded secrets dan destructive defaults.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Validasi syntax, CI behavior, artifact provenance, deployment health, migration sequencing, rollback, and failure recovery. Jangan mengklaim deploy berhasil jika hanya workflow file yang dibuat.

## Aturan khusus

- Jangan melakukan deployment atau restart production tanpa persetujuan eksplisit.
- Jangan menulis secrets ke repository, logs, command history, or generated reports.
- Gunakan least-privilege credentials dan pisahkan environment.
- Jangan menghapus resource, volume, database, or persistent data sebagai bagian cleanup otomatis tanpa approval.
- Pastikan migration ordering dan compatibility dengan versi aplikasi.
- Gunakan health checks dan smoke tests setelah deploy.
- Dokumentasikan manual recovery bila rollback otomatis tidak aman.

## Format output

- Deployment topology
- Pipeline stages
- Required secrets/permissions (names only)
- Release sequence
- Rollback/recovery procedure
- Validation results
- Operational limitations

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
