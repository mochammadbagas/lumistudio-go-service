---
name: security-review-generator
description: Performs threat-informed application security reviews across authentication, authorization, input handling, data exposure, dependencies, infrastructure configuration, and common vulnerability classes.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: security
  scope: backend-frontend-fullstack
---

# security-review-generator

## Tujuan

Melakukan security review berbasis threat model dan bukti implementasi, lalu menyusun temuan serta remediation plan yang aman.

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

### 1. THREAT MODEL
<<<<<<< HEAD

Identifikasi aset, trust boundaries, actors, entry points, sensitive data flows, external integrations, deployment assumptions, and abuse cases.

### 2. ATTACK SURFACE

Petakan routes, handlers, middleware, auth/session, roles/permissions, uploads, database queries, serialization, admin functions, secrets, and infrastructure exposure.

### 3. ASSESS

Periksa access control, authentication, session lifecycle, injection, XSS/CSRF, SSRF, path traversal, insecure file upload, cryptography, rate limiting, logging, error disclosure, dependency and configuration risks.

### 4. TRIAGE

Klasifikasikan temuan CRITICAL/HIGH/MEDIUM/LOW/INFO dengan exploit preconditions, impact, evidence, affected assets, and remediation.

### 5. REMEDIATE & VERIFY

=======
Identifikasi aset, trust boundaries, actors, entry points, sensitive data flows, external integrations, deployment assumptions, and abuse cases.

### 2. ATTACK SURFACE
Petakan routes, handlers, middleware, auth/session, roles/permissions, uploads, database queries, serialization, admin functions, secrets, and infrastructure exposure.

### 3. ASSESS
Periksa access control, authentication, session lifecycle, injection, XSS/CSRF, SSRF, path traversal, insecure file upload, cryptography, rate limiting, logging, error disclosure, dependency and configuration risks.

### 4. TRIAGE
Klasifikasikan temuan CRITICAL/HIGH/MEDIUM/LOW/INFO dengan exploit preconditions, impact, evidence, affected assets, and remediation.

### 5. REMEDIATE & VERIFY
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Terapkan hanya perubahan yang disetujui. Tambahkan regression/security tests dan verifikasi mitigasi tanpa melakukan eksploitasi destruktif atau mengakses sistem di luar scope.

## Aturan khusus

- Lakukan pengujian hanya pada repository, environment, dan aset yang secara eksplisit diizinkan.
- Jangan melakukan destructive testing, credential stuffing, denial-of-service, atau pengujian terhadap pihak ketiga.
- Jangan menampilkan secret atau data sensitif; redact bukti.
- Jangan menganggap middleware ada berarti seluruh endpoint terlindungi; periksa route coverage dan authorization object-level.
- Bedakan vulnerability yang terbukti dari potential risk dan hardening recommendation.
- Jangan menyarankan security through obscurity sebagai kontrol utama.
- Jangan mengubah auth, crypto, permission model, atau data handling tanpa analisis compatibility dan persetujuan.

## Format output

- Threat model
- Attack surface inventory
- Security findings by severity
- Evidence and impact
- Remediation plan
- Security regression tests
- Residual risks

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
