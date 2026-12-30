---
name: dependency-management-generator
description: Reviews project dependencies for necessity, compatibility, vulnerabilities, licensing, maintenance status, and upgrade impact, then plans safe dependency changes.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: maintenance
  scope: backend-frontend-fullstack
---

# dependency-management-generator

## Tujuan

Mengaudit dan mengelola dependency secara aman, termasuk kebutuhan aktual, versi, kompatibilitas, vulnerability, lisensi, dan dampak upgrade.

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

### 1. INVENTORY
<<<<<<< HEAD

Inventarisasi direct/transitive dependencies, runtime/toolchain versions, lockfiles, manifests, build tools, and vendored packages.

### 2. ASSESS

Periksa penggunaan aktual, duplicate capability, maintenance status, known vulnerabilities, license constraints, compatibility, and supply-chain risk using available authoritative sources/tools.

### 3. PLAN

Kelompokkan KEEP, UPDATE, REPLACE, REMOVE, INVESTIGATE. Susun urutan upgrade, breaking changes, migration notes, dan rollback approach.

### 4. CHANGE

Ubah hanya dependency yang disetujui. Gunakan package manager resmi, pertahankan lockfile, dan hindari upgrade massal yang tidak perlu.

### 5. VERIFY

=======
Inventarisasi direct/transitive dependencies, runtime/toolchain versions, lockfiles, manifests, build tools, and vendored packages.

### 2. ASSESS
Periksa penggunaan aktual, duplicate capability, maintenance status, known vulnerabilities, license constraints, compatibility, and supply-chain risk using available authoritative sources/tools.

### 3. PLAN
Kelompokkan KEEP, UPDATE, REPLACE, REMOVE, INVESTIGATE. Susun urutan upgrade, breaking changes, migration notes, dan rollback approach.

### 4. CHANGE
Ubah hanya dependency yang disetujui. Gunakan package manager resmi, pertahankan lockfile, dan hindari upgrade massal yang tidak perlu.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Jalankan tests, build, lint, vulnerability checks, license checks bila tersedia, dan periksa diff serta dependency graph.

## Aturan khusus

- Jangan menghapus dependency hanya berdasarkan pencarian nama; periksa indirect, plugin, build-time, dan dynamic usage.
- Jangan mengklaim bebas vulnerability tanpa menyebut tool/database dan waktu pemeriksaan.
- Jangan mengubah versi major tanpa analisis breaking changes.
- Jangan mengedit lockfile secara manual bila package manager dapat menghasilkan ulang.
- Jangan menambahkan dependency baru jika standard library atau dependency yang sudah ada cukup.
- Periksa lisensi dan sumber paket untuk dependency baru.
- Jangan menonaktifkan audit/security checks untuk membuat pipeline lulus.

## Format output

- Dependency inventory
- Risk and usage findings
- Recommended actions
- Upgrade/removal plan
- Compatibility notes
- Verification results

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
