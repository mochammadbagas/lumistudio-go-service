---
name: refactoring-workflow-generator
description: Plans and executes behavior-preserving refactoring with explicit scope, risk assessment, incremental changes, and regression checks. Use when improving code structure, reducing duplication, simplifying modules, or improving maintainability.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: code-quality
  scope: backend-frontend-fullstack
---

# refactoring-workflow-generator

## Tujuan

Merencanakan dan menjalankan refactoring yang menjaga perilaku eksternal tetap sama, dengan perubahan bertahap dan verifikasi.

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

### 1. BASELINE
<<<<<<< HEAD

Pahami tujuan refactor, scope, kontrak publik, arsitektur, dan kondisi test saat ini. Catat baseline build/test serta perilaku penting.

### 2. ASSESS

Identifikasi code smell yang benar-benar berdampak: coupling, cohesion rendah, duplikasi, kompleksitas, tanggung jawab bercampur, dependency direction, atau abstraksi yang tidak tepat.

### 3. PLAN

Susun rencana perubahan terkecil, urutan langkah, file terdampak, risiko kompatibilitas, dan test pembuktian behavior preservation. Minta persetujuan sebelum perubahan berisiko atau luas.

### 4. REFACTOR

Lakukan perubahan dalam unit kecil. Pertahankan API, schema, response, side effect, dan behavior kecuali perubahan kontrak memang diminta.

### 5. VERIFY

=======
Pahami tujuan refactor, scope, kontrak publik, arsitektur, dan kondisi test saat ini. Catat baseline build/test serta perilaku penting.

### 2. ASSESS
Identifikasi code smell yang benar-benar berdampak: coupling, cohesion rendah, duplikasi, kompleksitas, tanggung jawab bercampur, dependency direction, atau abstraksi yang tidak tepat.

### 3. PLAN
Susun rencana perubahan terkecil, urutan langkah, file terdampak, risiko kompatibilitas, dan test pembuktian behavior preservation. Minta persetujuan sebelum perubahan berisiko atau luas.

### 4. REFACTOR
Lakukan perubahan dalam unit kecil. Pertahankan API, schema, response, side effect, dan behavior kecuali perubahan kontrak memang diminta.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Jalankan test baseline dan regression, build, lint, static analysis, serta pemeriksaan diff. Pastikan tidak ada perubahan fungsional yang tidak disengaja.

## Aturan khusus

- Refactoring bukan kesempatan menambahkan fitur atau mengganti arsitektur tanpa kebutuhan.
- Jangan mengubah public API, database schema, format data, atau business rules tanpa persetujuan eksplisit.
- Jangan membuat abstraksi hanya untuk mengurangi jumlah baris kode.
- Jangan melakukan formatting massal yang mengaburkan diff kecuali diminta.
- Pertahankan compatibility dan migration path bila perubahan kontrak disetujui.
- Jika coverage tidak cukup, buat rencana verifikasi tambahan sebelum refactor berisiko.
- Jangan menghapus kode hanya karena tampak tidak dipakai; telusuri dynamic references dan entry points.

## Format output

- Tujuan dan scope
- Baseline
- Temuan refactoring
- Rencana dan risiko
- Perubahan per tahap
- Hasil regression verification
- Known limitations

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
