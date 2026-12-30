---
name: code-review-generator
description: Performs evidence-based code reviews and produces actionable findings for correctness, security, maintainability, performance, and consistency without modifying source code. Use when reviewing a pull request, commit, diff, module, or repository implementation.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: code-quality
  scope: backend-frontend-fullstack
---

# code-review-generator

## Tujuan

Melakukan code review berbasis bukti terhadap perubahan, modul, atau repository. Skill ini menemukan masalah dan memberi rekomendasi; tidak mengubah kode.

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

Tentukan target review: diff/commit/PR, file, modul, atau seluruh repository. Catat tujuan perubahan dan batasan eksplisit pengguna. Jika target tidak jelas, minta satu klarifikasi paling penting.

### 2. CONTEXT

Baca aturan repository, arsitektur, konvensi, test, dan PROJECT_CONTEXT.md bila tersedia. Verifikasi konteks terhadap implementasi terkini; jangan menganggap dokumentasi pasti benar.

### 3. REVIEW

Telusuri alur eksekusi dan dampak perubahan. Periksa correctness, edge cases, error handling, input validation, authorization, data integrity, concurrency, resource lifecycle, performance, maintainability, dan compatibility yang relevan.

### 4. REPORT

Laporkan hanya temuan yang didukung bukti. Setiap temuan memuat severity, lokasi file/baris, kondisi pemicu, dampak, alasan, dan saran perbaikan. Pisahkan bug nyata dari pertanyaan atau preferensi.

### 5. HANDOFF

=======
Tentukan target review: diff/commit/PR, file, modul, atau seluruh repository. Catat tujuan perubahan dan batasan eksplisit pengguna. Jika target tidak jelas, minta satu klarifikasi paling penting.

### 2. CONTEXT
Baca aturan repository, arsitektur, konvensi, test, dan PROJECT_CONTEXT.md bila tersedia. Verifikasi konteks terhadap implementasi terkini; jangan menganggap dokumentasi pasti benar.

### 3. REVIEW
Telusuri alur eksekusi dan dampak perubahan. Periksa correctness, edge cases, error handling, input validation, authorization, data integrity, concurrency, resource lifecycle, performance, maintainability, dan compatibility yang relevan.

### 4. REPORT
Laporkan hanya temuan yang didukung bukti. Setiap temuan memuat severity, lokasi file/baris, kondisi pemicu, dampak, alasan, dan saran perbaikan. Pisahkan bug nyata dari pertanyaan atau preferensi.

### 5. HANDOFF
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Berikan ringkasan risiko, hal yang sudah baik, area yang tidak dapat diverifikasi, dan urutan perbaikan. Jangan mengedit file kecuali pengguna secara eksplisit meminta tahap implementasi.

## Aturan khusus

- Default read-only: jangan mengubah source code, konfigurasi, dependency, test, atau dokumentasi.
- Prioritaskan temuan berdasarkan dampak: BLOCKER, CRITICAL, HIGH, MEDIUM, LOW, INFO.
- Jangan melaporkan style preference sebagai bug; tandai sebagai saran opsional.
- Jangan menyatakan sebuah masalah ada tanpa bukti jalur kode, kondisi, atau hasil pengujian yang relevan.
- Jangan menganggap tidak adanya test sebagai bukti bahwa implementasi salah; laporkan sebagai gap verifikasi.
- Periksa apakah temuan sudah ditangani di bagian lain sebelum melaporkannya.
- Jangan memperluas scope ke refactor besar yang tidak diperlukan.

## Format output

- Review scope dan asumsi
- Ringkasan hasil
- Temuan terurut severity
- Risiko dan dampak
- Area yang tidak dapat diverifikasi
- Rekomendasi prioritas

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
