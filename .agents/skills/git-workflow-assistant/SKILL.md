---
name: git-workflow-assistant
description: Helps plan and execute safe Git workflows including branch strategy, commits, pull requests, conflict resolution, release tagging, and repository hygiene.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: developer-workflow
  scope: backend-frontend-fullstack
---

# git-workflow-assistant

## Tujuan

Membantu workflow Git yang rapi dan aman, termasuk branch, commit, PR, conflict, tag, dan pemeriksaan repository.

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

### 1. INSPECT
<<<<<<< HEAD

Periksa branch aktif, status working tree, staged/unstaged changes, remotes, recent history, and repository conventions before suggesting commands.

### 2. PLAN

Tentukan tujuan: commit, branch, PR, merge, rebase, cherry-pick, tag, or cleanup. Jelaskan dampak dan pilih workflow paling aman.

### 3. PREPARE

Kelompokkan perubahan secara logis, periksa diff, pastikan tidak ada secret, generated noise, unrelated files, or accidental deletions.

### 4. EXECUTE

Jalankan hanya operasi yang diminta dan aman. Untuk operasi yang mengubah shared history atau remote state, minta persetujuan eksplisit.

### 5. VERIFY

=======
Periksa branch aktif, status working tree, staged/unstaged changes, remotes, recent history, and repository conventions before suggesting commands.

### 2. PLAN
Tentukan tujuan: commit, branch, PR, merge, rebase, cherry-pick, tag, or cleanup. Jelaskan dampak dan pilih workflow paling aman.

### 3. PREPARE
Kelompokkan perubahan secara logis, periksa diff, pastikan tidak ada secret, generated noise, unrelated files, or accidental deletions.

### 4. EXECUTE
Jalankan hanya operasi yang diminta dan aman. Untuk operasi yang mengubah shared history atau remote state, minta persetujuan eksplisit.

### 5. VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Periksa status, commit contents, branch relationships, remote result, and clean/expected working tree. Laporkan hash/refs hanya jika benar-benar tersedia.

## Aturan khusus

- Jangan menjalankan git reset --hard, clean -fd, force push, branch deletion, or history rewrite tanpa persetujuan eksplisit.
- Jangan melakukan commit atau push tanpa permintaan atau izin yang jelas.
- Jangan stage seluruh repository secara otomatis bila terdapat perubahan yang tidak terkait.
- Jangan menghapus perubahan pengguna atau overwrite uncommitted work.
- Periksa .env, keys, certificates, dumps, and generated secrets sebelum commit.
- Ikuti commit message and branch conventions yang sudah ada.
- Jika merge conflict terjadi, jangan memilih salah satu sisi secara membabi buta; pahami intent kedua perubahan.

## Format output

- Repository state
- Proposed Git operation
- Risk and impact
- Files/changes included
- Commands or actions performed
- Verification result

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
