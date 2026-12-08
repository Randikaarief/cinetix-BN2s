# CineTix — Sistem Pemesanan Tiket Bioskop Full-Stack

**CineTix** adalah aplikasi web pemesanan tiket bioskop ala TIX ID / CGV yang dibangun dengan **Go (Gin + pgx/v5)**, **PostgreSQL 16**, dan **Next.js (App Router + TypeScript + Tailwind CSS + TanStack Query)**.

Proyek ini berfokus pada penanganan logika bisnis nyata: **konsistensi data transaksional**, **anti double booking di bawah konkurensi tinggi**, **auto-expire penguncian kursi**, **validasi anti-bentrok jadwal studio**, dan **check-in QR atomik**.

---

## Mode Demo 1-Klik (Untuk Rekruter)

Buka halaman `/login` lalu klik langsung:
- **Masuk sebagai Pelanggan** (`demo.customer@cinetix.test`) — Jelajahi film, pilih jadwal, pilih kursi (Reguler/VIP), bayar simulasi dengan countdown server, lihat E-Ticket QR, dan cek riwayat pesanan.
- **Masuk sebagai Admin** (`demo.admin@cinetix.test`) — Akses dashboard penjualan harian & okupansi, kelola bioskop/studio/denah kursi, kelola jadwal anti-bentrok, scan check-in QR, dan sinkronisasi film TMDB.

---

## Daftar Tech Stack

| Lapisan | Teknologi | Alasan |
| --- | --- | --- |
| **Backend** | Go 1.23 + Gin + `pgx/v5` | Monolit modular (`auth`, `movies`, `cinemas`, `showtimes`, `bookings`, `payments`, `tickets`, `admin`) dengan performa tinggi dan kontrol SQL penuh |
| **Database** | PostgreSQL 16 (`btree_gist`) | Transaksi ACID, row-level locking (`FOR UPDATE`), `UNIQUE` constraint, dan GiST exclusion constraint |
| **Frontend** | Next.js 15 (App Router) + TypeScript + Tailwind CSS v4 | UI responsif mobile-first, aksesibel WCAG AA, navigasi keyboard peta kursi |
| **State / Fetching** | TanStack Query v5 | Polling peta kursi 6 detik, cache invalidation, penanganan HTTP 409 |
| **QR & Kamera** | `qrcode` & `html5-qrcode` | Generate QR di e-ticket & scan kamera langsung pada panel check-in admin |
| **Integrasi** | TMDB API v3 & Midtrans Sandbox (Snap + Webhook) | Katalog film tersinkron lokal + opsi pembayaran `simulation` atau `midtrans` |
| **Infra** | Docker Compose & GitHub Actions CI | Reproducible local stack & automated unit/integration testing |

---

## Arsitektur & ERD

- **ERD Lengkap**: [docs/ERD.md](docs/ERD.md)
- **Arsitektur & Diagram Alur**: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- **Spesifikasi OpenAPI**: [docs/openapi.yaml](docs/openapi.yaml) (dan Swagger UI di `http://localhost:8080/swagger`)

```mermaid
erDiagram
    users ||--o{ bookings : creates
    movies ||--o{ showtimes : scheduled_in
    cinemas ||--|{ studios : owns
    studios ||--|{ seats : contains
    studios ||--o{ showtimes : hosts
    showtimes ||--o{ bookings : receives
    bookings ||--|{ booking_seats : locks
    seats ||--o{ booking_seats : reserved_by
    bookings ||--o{ payments : logs
```

---

## Tiga Tantangan Teknis & Solusi

### 1. Mencegah Double Booking di Bawah Konkurensi Tinggi
Pendekatan **dua lapis pertahanan** pada `POST /api/v1/bookings`:
1. **Transaksi + Row-Level Locking Terurut**: Dalam satu transaksi DB, backend membersihkan kunci kadaluwarsa (*lazy expiry*), mengunci baris `showtimes` (`FOR UPDATE`), mengunci baris `seats` dengan urutan `ORDER BY id ASC FOR UPDATE` (mencegah *deadlock*), lalu memvalidasi ketersediaan kursi sebelum `INSERT`.
2. **Database Unique Constraint**: Tabel `booking_seats` menduplikasi `showtime_id` dan memasang `UNIQUE (showtime_id, seat_id)`. Jika dua transaksi tetap lolos, PostgreSQL menolak salah satu dengan SQLSTATE `23505`, yang diterjemahkan backend menjadi `HTTP 409 SEAT_TAKEN`.

### 2. Auto-Expire Penguncian Kursi & Race Pembayaran
- **Background Job per Menit**: Goroutine scheduler memanggil `ExpirePendingBookings` dengan `pg_try_advisory_xact_lock` (aman untuk multi-instance & idempoten) untuk mengubah booking `pending` yang melewati `expires_at` menjadi `expired` dan menghapus barisnya di `booking_seats`.
- **Lazy Expiry**: Endpoint `GET /showtimes/:id/seats`, `POST /bookings`, `GET /bookings/:id`, dan `GET /me/bookings` ikut membersihkan booking kedaluwarsa secara langsung tanpa menunggu cron.
- **Race Pembayaran vs Expire**: Pembayaran memakai query atomik `UPDATE bookings SET status='paid' ... WHERE id=$1 AND status='pending' AND expires_at > now()`. Jika `0` baris terpengaruh, pembayaran ditolak (`409 BOOKING_EXPIRED`).

### 3. Validasi Bentrok Jadwal Studio (Termasuk Jeda 15 Menit)
- Backend menghitung `end_time = start_time + duration_mins + 15 menit` jeda bersih-bersih.
- PostgreSQL memasang **GiST Exclusion Constraint**:
  ```sql
  ALTER TABLE showtimes ADD CONSTRAINT no_overlap
  EXCLUDE USING gist (studio_id WITH =, tstzrange(start_time, end_time, '[)') WITH &&);
  ```
- Batas interval half-open `[)` mengizinkan jadwal berurutan tepat di batas `end_time` (mis. `[14:00, 16:15)` dan `[16:15, 18:30)`), dan menolak irisan apa pun dengan `HTTP 409 SHOWTIME_CONFLICT`.

---

## Cara Menjalankan Secara Lokal

### Opsi A: Docker Compose (Direkomendasikan)

1. Salin konfigurasi environment:
   ```bash
   cp .env.example .env
   ```
2. Jalankan seluruh stack (`postgres`, `api`, `web`):
   ```bash
   docker compose up --build
   ```
3. Akses aplikasi:
   - **Frontend Web**: http://localhost:3000
   - **Backend Go API**: http://localhost:8080/health
   - **Swagger UI**: http://localhost:8080/swagger

> Secara bawaan (`AUTO_MIGRATE=true`, `AUTO_SEED=true`, `PAYMENT_MODE=simulation`), database langsung bermigrasi dan terisi 2 akun demo, 5 bioskop di 3 kota (Jakarta, Bandung, Surabaya), 12 studio, 20 film, jadwal 7 hari ke depan, serta contoh booking lunas & siap check-in.

### Opsi B: Uji Konkurensi (50 Request Paralel)

Setelah API berjalan di port `8080`:
```bash
node scripts/concurrency_test.mjs
```
Output yang diharapkan:
```text
CineTix Concurrency Test (50 parallel requests)
Completed in ... ms
HTTP status breakdown: { '201': 1, '409': 49 }
PASS: Exactly 1 request succeeded (201) and 49 requests rejected cleanly (409 SEAT_TAKEN).
```

### Opsi C: Menjalankan Unit & Integration Test Go

```bash
cd apps/api
TEST_DATABASE_URL="postgres://cinetix:cinetix_secret@localhost:5432/cinetix?sslmode=disable" go test -v -race ./...
```

---

## Struktur Repositori

```text
cinetix/
├── apps/
│   ├── web/              # Next.js 15 App Router + TypeScript + Tailwind CSS
│   └── api/              # Go (Gin + pgx/v5) modular monolith + OpenAPI
├── db/
│   └── migrations/       # Migrasi SQL terversi (PostgreSQL 16)
├── scripts/
│   ├── concurrency_test.mjs
│   └── reset_demo.sql
├── docs/
│   ├── ERD.md
│   ├── ARCHITECTURE.md
│   └── openapi.yaml
├── docker-compose.yml
├── .env.example
└── README.md
```
