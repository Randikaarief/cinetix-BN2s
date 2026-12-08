# Entity Relationship Diagram (ERD) — CineTix

```mermaid
erDiagram
    users ||--o{ bookings : "membuat"
    movies ||--o{ showtimes : "ditayangkan"
    cinemas ||--|{ studios : "memiliki"
    studios ||--|{ seats : "berisi"
    studios ||--o{ showtimes : "menyelenggarakan"
    showtimes ||--o{ bookings : "dipesan_untuk"
    showtimes ||--o{ booking_seats : "mengunci_kursi"
    bookings ||--|{ booking_seats : "mencakup"
    seats ||--o{ booking_seats : "ditempati"
    bookings ||--o{ payments : "audit_transaksi"

    users {
        bigint id PK
        text name
        text email UK
        text password_hash
        text role "customer | admin"
        boolean is_demo
        timestamptz created_at
    }

    movies {
        bigint id PK
        bigint tmdb_id UK
        text title
        text overview
        text poster_url
        text backdrop_url
        text trailer_key
        int duration_mins
        numeric rating
        date release_date
        text status "now_playing | coming_soon | archived"
        timestamptz synced_at
    }

    cinemas {
        bigint id PK
        text name
        text city
        text address
        boolean is_core
    }

    studios {
        bigint id PK
        bigint cinema_id FK
        text name
        int total_rows
        int total_cols
        boolean is_core
    }

    seats {
        bigint id PK
        bigint studio_id FK
        text row_label
        int seat_number
        text type "regular | vip"
        numeric price_multiplier
        boolean is_active
    }

    showtimes {
        bigint id PK
        bigint movie_id FK
        bigint studio_id FK
        timestamptz start_time
        timestamptz end_time "start + duration + 15m"
        bigint price
        timestamptz created_at
    }

    bookings {
        bigint id PK
        text booking_code UK
        bigint user_id FK
        bigint showtime_id FK
        bigint total_price
        text status "pending | paid | expired"
        text qr_token UK
        boolean is_used
        timestamptz used_at
        timestamptz expires_at
        timestamptz paid_at
        text payment_ref
        timestamptz created_at
    }

    booking_seats {
        bigint id PK
        bigint booking_id FK
        bigint showtime_id FK "duplikasi untuk UNIQUE"
        bigint seat_id FK
        bigint price
    }

    payments {
        bigint id PK
        bigint booking_id FK
        text provider "simulation | midtrans"
        text order_id
        bigint gross_amount
        text status
        jsonb raw_payload
        timestamptz created_at
    }
```
