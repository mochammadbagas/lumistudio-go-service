---
name: production-readiness-generator
description: Assesses whether a software system is ready for production deployment, covering security, configuration, reliability, observability, data protection, operations, and recovery.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: release
  scope: backend-frontend-fullstack
---

# production-readiness-generator

## Tujuan

Mengevaluasi kesiapan sistem untuk production dan menghasilkan checklist serta remediation plan berbasis risiko.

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

### 1. SYSTEM PROFILE
<<<<<<< HEAD

Petakan aplikasi, deployment topology, runtime, database, storage, network, external services, environments, dan owner operasional.

### 2. READINESS AUDIT

Periksa konfigurasi environment, secret handling, auth, authorization, input validation, dependency health, resource limits, health checks, logs, metrics, tracing, backup, restore, migrations, TLS, rate limiting, dan failure handling.

### 3. RISK TRIAGE

Klasifikasikan temuan sebagai RELEASE BLOCKER, HIGH, MEDIUM, LOW, atau ACCEPTED RISK. Sertakan bukti dan konsekuensi.

### 4. REMEDIATION

Susun perbaikan yang dapat ditindaklanjuti. Jangan mengubah production resources atau menjalankan deployment tanpa persetujuan eksplisit.

### 5. GO/NO-GO

=======
Petakan aplikasi, deployment topology, runtime, database, storage, network, external services, environments, dan owner operasional.

### 2. READINESS AUDIT
Periksa konfigurasi environment, secret handling, auth, authorization, input validation, dependency health, resource limits, health checks, logs, metrics, tracing, backup, restore, migrations, TLS, rate limiting, dan failure handling.

### 3. RISK TRIAGE
Klasifikasikan temuan sebagai RELEASE BLOCKER, HIGH, MEDIUM, LOW, atau ACCEPTED RISK. Sertakan bukti dan konsekuensi.

### 4. REMEDIATION
Susun perbaikan yang dapat ditindaklanjuti. Jangan mengubah production resources atau menjalankan deployment tanpa persetujuan eksplisit.

### 5. GO/NO-GO
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Verifikasi remediation, dokumentasikan residual risks, rollback/restore readiness, operational ownership, dan keputusan GO, CONDITIONAL GO, atau NO-GO.

## Aturan khusus

- Jangan menyatakan production-ready hanya karena build berhasil.
- Jangan menampilkan nilai secret, token, password, private key, atau data pribadi dalam laporan.
- Periksa backup dengan bukti restore test; keberadaan file backup saja bukan bukti recoverability.
- Jangan menjalankan deployment, migrasi production, atau perubahan firewall/DNS tanpa persetujuan eksplisit.
- Jangan menganggap konfigurasi development aman untuk production.
- Catat asumsi, item yang tidak dapat diverifikasi, dan risiko yang sengaja diterima.
- Pastikan prosedur rollback atau forward recovery realistis terhadap jenis perubahan.

## Format output

- System/deployment profile
- Readiness checklist
- Release blockers
- Risk register
- Remediation plan
- Rollback and recovery assessment
- GO/NO-GO recommendation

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
