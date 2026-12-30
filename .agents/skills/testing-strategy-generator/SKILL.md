---
name: testing-strategy-generator
description: Analyzes a software project and creates a practical testing strategy, test matrix, and prioritized test cases across unit, integration, contract, end-to-end, and non-functional testing.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: quality-assurance
  scope: backend-frontend-fullstack
---

# testing-strategy-generator

## Tujuan

Menyusun strategi testing yang sesuai arsitektur dan risiko sistem, mengidentifikasi gap, serta menghasilkan test matrix dan test cases yang dapat dijalankan.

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

Petakan stack, arsitektur, entry points, modul, API, data model, external integrations, auth boundaries, dan test tooling yang benar-benar ada.

### 2. RISK ANALYSIS

Identifikasi risiko berdasarkan dampak kegagalan, frekuensi perubahan, kompleksitas, security boundary, transaksi/data integrity, dan ketergantungan eksternal.

### 3. GAP ANALYSIS

Inventarisasi test yang tersedia dan bandingkan dengan behavior penting. Jangan mengasumsikan test coverage dari jumlah test saja.

### 4. STRATEGY

Pilih level test yang tepat: unit, integration, API/contract, end-to-end, security, performance, migration, dan smoke test. Definisikan fixture, isolation, mocking, test data, dan environment.

### 5. EXECUTION PLAN

=======
Petakan stack, arsitektur, entry points, modul, API, data model, external integrations, auth boundaries, dan test tooling yang benar-benar ada.

### 2. RISK ANALYSIS
Identifikasi risiko berdasarkan dampak kegagalan, frekuensi perubahan, kompleksitas, security boundary, transaksi/data integrity, dan ketergantungan eksternal.

### 3. GAP ANALYSIS
Inventarisasi test yang tersedia dan bandingkan dengan behavior penting. Jangan mengasumsikan test coverage dari jumlah test saja.

### 4. STRATEGY
Pilih level test yang tepat: unit, integration, API/contract, end-to-end, security, performance, migration, dan smoke test. Definisikan fixture, isolation, mocking, test data, dan environment.

### 5. EXECUTION PLAN
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Buat test matrix dengan priority, scenario, expected result, automation level, prerequisite, dan command. Implementasikan test hanya jika diminta; jalankan dan laporkan hasil secara akurat.

## Aturan khusus

- Test harus memvalidasi behavior dan acceptance criteria, bukan implementasi internal yang rapuh.
- Utamakan test deterministik, isolated, repeatable, dan aman dijalankan.
- Jangan menggunakan production credentials atau production data.
- Jangan membuat test bergantung pada urutan eksekusi atau layanan eksternal yang tidak dikendalikan tanpa alasan.
- Jangan mengurangi assertion atau melemahkan test untuk menghilangkan kegagalan.
- Bedakan test tidak ada, test gagal, test dilewati, dan test tidak dapat dijalankan.
- Untuk perubahan database, sertakan migration dan rollback/forward-recovery considerations.

## Format output

- Project testing profile
- Risk-based test strategy
- Coverage/gap matrix
- Prioritized test cases
- Automation recommendations
- Commands and environment requirements
- Execution results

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
