---
name: performance-optimization-generator
description: Finds and validates performance bottlenecks using measurement, profiling, workload analysis, and targeted optimization while preserving correctness.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: performance
  scope: backend-frontend-fullstack
---

# performance-optimization-generator

## Tujuan

Mengidentifikasi bottleneck dengan pengukuran, membuat prioritas optimasi, dan memverifikasi hasil tanpa mengorbankan correctness.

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

Tentukan workload, SLO/target, environment, data shape, concurrency, and measurement method. Ambil baseline yang repeatable.

### 2. PROFILE

Gunakan profiler, traces, metrics, query plans, browser tooling, or benchmarks yang tersedia untuk menemukan bottleneck nyata.

### 3. ANALYZE

Bedakan CPU, memory, allocation, I/O, network, database, rendering, caching, and contention. Identifikasi bottleneck utama dan dampaknya.

### 4. OPTIMIZE

Pilih perubahan paling kecil dengan expected benefit dan risk. Pertahankan correctness, security, consistency, and resource limits.

### 5. MEASURE

=======
Tentukan workload, SLO/target, environment, data shape, concurrency, and measurement method. Ambil baseline yang repeatable.

### 2. PROFILE
Gunakan profiler, traces, metrics, query plans, browser tooling, or benchmarks yang tersedia untuk menemukan bottleneck nyata.

### 3. ANALYZE
Bedakan CPU, memory, allocation, I/O, network, database, rendering, caching, and contention. Identifikasi bottleneck utama dan dampaknya.

### 4. OPTIMIZE
Pilih perubahan paling kecil dengan expected benefit dan risk. Pertahankan correctness, security, consistency, and resource limits.

### 5. MEASURE
>>>>>>> d1f7af82a3c4ee134ef9478954c3eb2a3061e352
Ulangi workload yang sama. Bandingkan latency percentiles, throughput, resource usage, error rate, and confidence. Laporkan bila hasil tidak signifikan.

## Aturan khusus

- Jangan mengoptimalkan berdasarkan intuisi tanpa baseline atau bukti.
- Jangan menyatakan peningkatan performa tanpa perbandingan pengukuran yang setara.
- Jangan mengorbankan validasi, authorization, durability, atau correctness demi speed.
- Jangan menambahkan cache tanpa strategi invalidation, staleness, and failure behavior.
- Jangan menjalankan load test terhadap production atau layanan pihak ketiga tanpa izin dan batas aman.
- Catat hardware/runtime/environment karena hasil benchmark bergantung konteks.
- Jangan melakukan optimasi luas bila bottleneck belum teridentifikasi.

## Format output

- Workload and target
- Baseline measurements
- Profile evidence
- Bottleneck ranking
- Optimization plan
- Before/after comparison
- Trade-offs and remaining bottlenecks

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
