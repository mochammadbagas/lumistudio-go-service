---
name: technical-documentation-generator
description: Creates and maintains accurate technical documentation from verified repository implementation, including architecture, APIs, modules, database, setup, operations, and handover guides.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: documentation
  scope: backend-frontend-fullstack
---

# technical-documentation-generator

## Tujuan

Membuat atau memperbarui dokumentasi teknis berdasarkan implementasi aktual, dengan pemisahan fakta terverifikasi, informasi terdokumentasi, dan hal yang belum diketahui.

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

### 1. SCOPE
<<<<<<< HEAD

Tentukan audiens, tujuan, dokumen yang diminta, format, dan bagian repository yang menjadi sumber.

### 2. DISCOVER

Periksa source code, configuration, schemas, routes, tests, scripts, deployment files, dan dokumentasi yang sudah ada.

### 3. STRUCTURE

Rancang struktur dokumen yang sesuai: overview, architecture, setup, modules, API, database, security, integrations, testing, deployment, operations, troubleshooting, dan handover.

### 4. AUTHOR

Tulis dokumentasi ringkas namun lengkap. Sertakan contoh yang valid, prerequisites, commands, expected output, diagrams bila membantu, dan cross-links.

### 5. VALIDATE

=======
Tentukan audiens, tujuan, dokumen yang diminta, format, dan bagian repository yang menjadi sumber.

### 2. DISCOVER
Periksa source code, configuration, schemas, routes, tests, scripts, deployment files, dan dokumentasi yang sudah ada.

### 3. STRUCTURE
Rancang struktur dokumen yang sesuai: overview, architecture, setup, modules, API, database, security, integrations, testing, deployment, operations, troubleshooting, dan handover.

### 4. AUTHOR
Tulis dokumentasi ringkas namun lengkap. Sertakan contoh yang valid, prerequisites, commands, expected output, diagrams bila membantu, dan cross-links.

### 5. VALIDATE
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Cocokkan setiap klaim dengan implementasi. Uji command dan endpoint bila aman. Tandai informasi NOT VERIFIED; perbarui indeks atau referensi yang terdampak.

## Aturan khusus

- Jangan mengarang endpoint, environment variable, schema, command, atau fitur.
- Jangan menyalin secret atau contoh credential nyata ke dokumentasi.
- Bedakan implementasi aktual dari rencana, placeholder, dan rekomendasi.
- Pertahankan dokumen yang masih akurat dan gunakan perubahan minimal.
- Jangan mengubah source code untuk menyesuaikan dokumentasi kecuali diminta secara terpisah.
- Contoh request/response harus konsisten dengan kontrak aktual.
- Jangan menandai dokumentasi selesai sebelum tautan internal, command, dan klaim penting diperiksa.

## Format output

- Dokumen yang dibuat/diubah
- Audiens dan scope
- Sumber verifikasi
- Informasi yang belum terverifikasi
- Validasi command/contoh
- Daftar dokumentasi lanjutan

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
