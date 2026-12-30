---
name: debugging-workflow-generator
description: Investigates software defects through reproduction, evidence collection, root-cause analysis, controlled fixes, and regression verification. Use when diagnosing errors, unexpected behavior, crashes, failing requests, or test failures.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: troubleshooting
  scope: backend-frontend-fullstack
---

# debugging-workflow-generator

## Tujuan

Mendiagnosis bug secara sistematis dari gejala sampai akar penyebab, lalu melakukan perbaikan terbatas dan verifikasi regresi bila diizinkan.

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

### 1. UNDERSTAND
<<<<<<< HEAD

Rangkum gejala, expected behavior, actual behavior, lingkungan, langkah reproduksi, frekuensi, dan dampak. Jangan mengarang detail yang belum tersedia.

### 2. REPRODUCE

Cari cara reproduksi yang paling kecil dan aman. Jalankan test atau perintah diagnostik yang relevan. Catat output, log, stack trace, request/response yang telah disanitasi, dan kondisi lingkungan.

### 3. TRACE

Telusuri alur dari titik masuk sampai titik kegagalan. Bentuk beberapa hipotesis, lalu uji satu per satu dengan bukti. Bedakan root cause dari symptom dan contributing factors.

### 4. FIX

Sebelum mengubah kode, jelaskan akar penyebab dan rencana perbaikan. Terapkan perubahan terkecil yang menyelesaikan penyebab, hanya dalam scope yang diizinkan.

### 5. VERIFY

=======
Rangkum gejala, expected behavior, actual behavior, lingkungan, langkah reproduksi, frekuensi, dan dampak. Jangan mengarang detail yang belum tersedia.

### 2. REPRODUCE
Cari cara reproduksi yang paling kecil dan aman. Jalankan test atau perintah diagnostik yang relevan. Catat output, log, stack trace, request/response yang telah disanitasi, dan kondisi lingkungan.

### 3. TRACE
Telusuri alur dari titik masuk sampai titik kegagalan. Bentuk beberapa hipotesis, lalu uji satu per satu dengan bukti. Bedakan root cause dari symptom dan contributing factors.

### 4. FIX
Sebelum mengubah kode, jelaskan akar penyebab dan rencana perbaikan. Terapkan perubahan terkecil yang menyelesaikan penyebab, hanya dalam scope yang diizinkan.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Jalankan reproducer, test terkait, regression test, lint/build yang relevan. Pastikan perilaku lain tidak berubah. Laporkan PASS, FAIL, BLOCKED, atau NOT VERIFIED.

## Aturan khusus

- Jangan menebak akar masalah dari pesan error saja.
- Jangan melakukan banyak perubahan spekulatif sekaligus.
- Pertahankan bukti sebelum dan sesudah perbaikan.
- Jangan menghapus test, menonaktifkan validasi, atau menelan error untuk membuat test terlihat lulus.
- Jangan mengubah data production atau menjalankan perintah destruktif tanpa persetujuan eksplisit.
- Jika tidak dapat mereproduksi masalah, nyatakan keterbatasan dan lanjutkan hanya dengan analisis statis yang relevan.
- Jangan mengubah dependency atau konfigurasi lingkungan kecuali terbukti diperlukan dan disetujui.

## Format output

- Gejala dan expected/actual behavior
- Langkah reproduksi
- Bukti diagnostik
- Hipotesis yang diuji
- Root cause dan faktor pendukung
- Perubahan yang dilakukan (jika diizinkan)
- Hasil verifikasi dan risiko tersisa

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
