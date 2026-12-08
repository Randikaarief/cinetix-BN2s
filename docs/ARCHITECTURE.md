# Arsitektur & Diagram Alur — CineTix

## 1. Arsitektur Monolit Modular

```mermaid
flowchart LR
    Browser["Next.js App Router (Frontend)"] -->|"REST JSON + httpOnly JWT Cookie"| API["Go + Gin Modular Monolith (:8080)"]
    API -->|"pgx/v5 Pool + Row Locking + GiST"| PG[("PostgreSQL 16")]
    API -->|"Daily Cron / Manual Sync"| TMDB["TMDB API v3"]
    API -->|"Snap Token & SHA512 Webhook"| Midtrans["Midtrans Sandbox"]
    API -->|"1-Minute Ticker + Advisory Lock"| Expire["Auto-Expire Job"]
```

## 2. Alur Anti Double Booking & Pembayaran

```mermaid
sequenceDiagram
    participant U1 as User A
    participant U2 as User B
    participant API as Go API (POST /bookings)
    participant DB as PostgreSQL

    par Request Bersamaan ke Kursi C5
        U1->>API: POST /bookings (showtime=1, seat=C5)
        U2->>API: POST /bookings (showtime=1, seat=C5)
    end

    API->>DB: BEGIN + Lazy Expire showtime=1
    API->>DB: SELECT showtimes FOR UPDATE
    API->>DB: SELECT seats ORDER BY id FOR UPDATE
    API->>DB: INSERT bookings (pending, expires_at = +10m)
    API->>DB: INSERT booking_seats (UNIQUE showtime_id, seat_id)
    DB-->>U1: COMMIT -> 201 Created
    DB-->>U2: 23505 / conflict -> 409 SEAT_TAKEN

    U1->>API: POST /bookings/:id/pay
    API->>DB: UPDATE bookings SET status='paid', qr_token=... WHERE status='pending' AND expires_at > now()
    DB-->>U1: 200 OK + E-Ticket QR Token
```

## 3. Siklus Status Booking

```mermaid
stateDiagram-v2
    [*] --> pending: POST /bookings (kunci 10 menit)
    pending --> paid: Bayar sukses sebelum expires_at
    pending --> expired: Lewat expires_at (cron/lazy) atau cancel
    paid --> checked_in: Admin scan QR (is_used = true)
```
