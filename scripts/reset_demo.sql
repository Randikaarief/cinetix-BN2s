-- Reset transactional demo data while preserving master cinemas, studios, seats, movies, and users
BEGIN;
TRUNCATE TABLE payments, booking_seats, bookings RESTART IDENTITY CASCADE;
COMMIT;
