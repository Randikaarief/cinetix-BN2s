package bookings

import (
	"context"
	"errors"
	"math"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxSeatsPerBooking = 6
	LockDuration       = 10 * time.Minute
	MaxDeadlockRetries = 3
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

type BookedSeat struct {
	SeatID     int64  `json:"seat_id"`
	RowLabel   string `json:"row_label"`
	SeatNumber int    `json:"seat_number"`
	Label      string `json:"label"`
	Type       string `json:"type"`
	Price      int64  `json:"price"`
}

type BookingDetail struct {
	ID          int64        `json:"id"`
	BookingCode string       `json:"booking_code"`
	UserID      int64        `json:"user_id"`
	ShowtimeID  int64        `json:"showtime_id"`
	TotalPrice  int64        `json:"total_price"`
	Status      string       `json:"status"`
	QRToken     *string      `json:"qr_token,omitempty"`
	IsUsed      bool         `json:"is_used"`
	UsedAt      *time.Time   `json:"used_at"`
	ExpiresAt   time.Time    `json:"expires_at"`
	PaidAt      *time.Time   `json:"paid_at"`
	PaymentRef  *string      `json:"payment_ref,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	MovieID     int64        `json:"movie_id"`
	MovieTitle  string       `json:"movie_title"`
	PosterURL   string       `json:"poster_url"`
	CinemaName  string       `json:"cinema_name"`
	City        string       `json:"city"`
	StudioName  string       `json:"studio_name"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	Seats       []BookedSeat `json:"seats"`
}

type createBookingReq struct {
	ShowtimeID int64   `json:"showtime_id" binding:"required,gt=0"`
	SeatIDs    []int64 `json:"seat_ids" binding:"required,min=1,max=6"`
}

// DeduplicateAndSortSeatIDs ensures unique, ascending seat IDs to prevent lock-order deadlocks.
func DeduplicateAndSortSeatIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func (h *Handler) CreateBooking(c *gin.Context) {
	var req createBookingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Pilih 1 sampai 6 kursi yang valid untuk memesan.")
		return
	}

	seatIDs := DeduplicateAndSortSeatIDs(req.SeatIDs)
	if len(seatIDs) == 0 || len(seatIDs) > MaxSeatsPerBooking {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Jumlah kursi harus antara 1 sampai 6 kursi unik.")
		return
	}

	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	for attempt := 0; attempt < MaxDeadlockRetries; attempt++ {
		booking, status, code, msg, err := h.tryCreateBookingTx(ctx, userID, req.ShowtimeID, seatIDs)
		if err == nil {
			middleware.LogEvent("booking_created", map[string]any{
				"booking_id":   booking.ID,
				"booking_code": booking.BookingCode,
				"user_id":      userID,
				"showtime_id":  req.ShowtimeID,
				"seat_count":   len(seatIDs),
				"total_price":  booking.TotalPrice,
			})
			pkg.RespondCreated(c, gin.H{
				"booking":     booking,
				"server_time": time.Now().UTC(),
			})
			return
		}

		// Retry only on deadlock (40P01) or serialization failure (40001)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "40001") && attempt < MaxDeadlockRetries-1 {
			time.Sleep(time.Duration(15*(attempt+1)) * time.Millisecond)
			continue
		}

		pkg.RespondError(c, status, code, msg)
		return
	}
}

func (h *Handler) tryCreateBookingTx(ctx context.Context, userID, showtimeID int64, seatIDs []int64) (*BookingDetail, int, string, string, error) {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi pemesanan.", err
	}
	defer tx.Rollback(ctx)

	// 1. Lazy expiry cleanup for this showtime inside the transaction
	if _, err := tx.Exec(ctx, `
		WITH expired AS (
			UPDATE bookings
			SET status = 'expired'
			WHERE showtime_id = $1 AND status = 'pending' AND expires_at < now()
			RETURNING id
		)
		DELETE FROM booking_seats
		WHERE booking_id IN (SELECT id FROM expired)
	`, showtimeID); err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membersihkan kunci kedaluwarsa.", err
	}

	// 2. Lock showtime row and validate schedule is still upcoming
	var studioID, basePrice int64
	var startTime time.Time
	err = tx.QueryRow(ctx, `
		SELECT studio_id, price, start_time
		FROM showtimes
		WHERE id = $1
		FOR UPDATE
	`, showtimeID).Scan(&studioID, &basePrice, &startTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, http.StatusNotFound, "SHOWTIME_NOT_FOUND", "Jadwal tayang tidak ditemukan.", err
		}
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa jadwal.", err
	}
	if !startTime.After(time.Now().UTC()) {
		return nil, http.StatusUnprocessableEntity, "SHOWTIME_STARTED", "Jadwal tayang sudah dimulai atau selesai.", errors.New("showtime started")
	}

	// 3. Lock target seats in ascending ID order to avoid deadlocks
	rows, err := tx.Query(ctx, `
		SELECT id, studio_id, row_label, seat_number, type, price_multiplier::float8, is_active
		FROM seats
		WHERE id = ANY($1)
		ORDER BY id ASC
		FOR UPDATE
	`, seatIDs)
	if err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengunci kursi.", err
	}

	type seatLockInfo struct {
		ID         int64
		StudioID   int64
		RowLabel   string
		SeatNumber int
		Type       string
		Multiplier float64
		IsActive   bool
		SeatPrice  int64
	}
	lockedSeats := make([]seatLockInfo, 0, len(seatIDs))
	for rows.Next() {
		var s seatLockInfo
		if err := rows.Scan(&s.ID, &s.StudioID, &s.RowLabel, &s.SeatNumber, &s.Type, &s.Multiplier, &s.IsActive); err != nil {
			rows.Close()
			return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca data kursi.", err
		}
		s.SeatPrice = int64(math.Round(float64(basePrice) * s.Multiplier))
		lockedSeats = append(lockedSeats, s)
	}
	rows.Close()

	if len(lockedSeats) != len(seatIDs) {
		return nil, http.StatusBadRequest, "INVALID_SEAT", "Sebagian kursi tidak ditemukan.", errors.New("seat count mismatch")
	}

	var totalPrice int64
	for _, s := range lockedSeats {
		if s.StudioID != studioID {
			return nil, http.StatusBadRequest, "SEAT_STUDIO_MISMATCH", "Kursi bukan milik studio pada jadwal ini.", errors.New("studio mismatch")
		}
		if !s.IsActive {
			return nil, http.StatusUnprocessableEntity, "SEAT_DISABLED", "Kursi yang dipilih sedang dinonaktifkan.", errors.New("seat disabled")
		}
		totalPrice += s.SeatPrice
	}

	// 4. Verify none of the requested seats are already in booking_seats for this showtime
	var takenSeatID int64
	err = tx.QueryRow(ctx, `
		SELECT seat_id
		FROM booking_seats
		WHERE showtime_id = $1 AND seat_id = ANY($2)
		LIMIT 1
	`, showtimeID, seatIDs).Scan(&takenSeatID)
	if err == nil {
		return nil, http.StatusConflict, "SEAT_TAKEN", "Kursi sudah dipesan atau sedang dikunci pengguna lain.", errors.New("seat taken")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa ketersediaan kursi.", err
	}

	// 5. Insert pending booking + booking_seats (second layer of defense: UNIQUE(showtime_id, seat_id))
	bookingCode, err := pkg.GenerateBookingCode(time.Now())
	if err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat kode booking.", err
	}

	var bookingID int64
	var expiresAt, createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (booking_code, user_id, showtime_id, total_price, status, expires_at)
		VALUES ($1, $2, $3, $4, 'pending', now() + interval '10 minutes')
		RETURNING id, expires_at, created_at
	`, bookingCode, userID, showtimeID, totalPrice).Scan(&bookingID, &expiresAt, &createdAt)
	if err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan booking.", err
	}

	for _, s := range lockedSeats {
		_, err := tx.Exec(ctx, `
			INSERT INTO booking_seats (booking_id, showtime_id, seat_id, price)
			VALUES ($1, $2, $3, $4)
		`, bookingID, showtimeID, s.ID, s.SeatPrice)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return nil, http.StatusConflict, "SEAT_TAKEN", "Kursi sudah dipesan oleh pengguna lain.", err
			}
			return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengunci kursi booking.", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyelesaikan transaksi booking.", err
	}

	detail, err := h.fetchBookingDetail(ctx, bookingID)
	if err != nil {
		// Fallback minimal response if fetch fails post-commit
		seatsResp := make([]BookedSeat, 0, len(lockedSeats))
		for _, s := range lockedSeats {
			seatsResp = append(seatsResp, BookedSeat{
				SeatID:     s.ID,
				RowLabel:   s.RowLabel,
				SeatNumber: s.SeatNumber,
				Label:      s.RowLabel + strconv.Itoa(s.SeatNumber),
				Type:       s.Type,
				Price:      s.SeatPrice,
			})
		}
		return &BookingDetail{
			ID:          bookingID,
			BookingCode: bookingCode,
			UserID:      userID,
			ShowtimeID:  showtimeID,
			TotalPrice:  totalPrice,
			Status:      "pending",
			ExpiresAt:   expiresAt,
			CreatedAt:   createdAt,
			Seats:       seatsResp,
		}, http.StatusCreated, "", "", nil
	}

	return detail, http.StatusCreated, "", "", nil
}

func (h *Handler) fetchBookingDetail(ctx context.Context, bookingID int64) (*BookingDetail, error) {
	var b BookingDetail
	err := h.db.QueryRow(ctx, `
		SELECT b.id, b.booking_code, b.user_id, b.showtime_id, b.total_price, b.status,
		       b.qr_token, b.is_used, b.used_at, b.expires_at, b.paid_at, b.payment_ref, b.created_at,
		       m.id, m.title, m.poster_url, ci.name, ci.city, st.name, s.start_time, s.end_time
		FROM bookings b
		JOIN showtimes s ON s.id = b.showtime_id
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE b.id = $1
	`, bookingID).Scan(
		&b.ID, &b.BookingCode, &b.UserID, &b.ShowtimeID, &b.TotalPrice, &b.Status,
		&b.QRToken, &b.IsUsed, &b.UsedAt, &b.ExpiresAt, &b.PaidAt, &b.PaymentRef, &b.CreatedAt,
		&b.MovieID, &b.MovieTitle, &b.PosterURL, &b.CinemaName, &b.City, &b.StudioName, &b.StartTime, &b.EndTime,
	)
	if err != nil {
		return nil, err
	}

	if b.Status != "paid" {
		b.QRToken = nil
	}

	rows, err := h.db.Query(ctx, `
		SELECT bs.seat_id, se.row_label, se.seat_number, se.type, bs.price
		FROM booking_seats bs
		JOIN seats se ON se.id = bs.seat_id
		WHERE bs.booking_id = $1
		ORDER BY length(se.row_label), se.row_label, se.seat_number
	`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	b.Seats = make([]BookedSeat, 0)
	for rows.Next() {
		var bs BookedSeat
		if err := rows.Scan(&bs.SeatID, &bs.RowLabel, &bs.SeatNumber, &bs.Type, &bs.Price); err != nil {
			return nil, err
		}
		bs.Label = bs.RowLabel + strconv.Itoa(bs.SeatNumber)
		b.Seats = append(b.Seats, bs)
	}
	return &b, nil
}

func (h *Handler) GetBooking(c *gin.Context) {
	bookingID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || bookingID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID booking tidak valid.")
		return
	}

	ctx := c.Request.Context()

	// Lazy expiry check for this specific booking
	_, _ = h.db.Exec(ctx, `
		WITH expired AS (
			UPDATE bookings
			SET status = 'expired'
			WHERE id = $1 AND status = 'pending' AND expires_at < now()
			RETURNING id
		)
		DELETE FROM booking_seats WHERE booking_id IN (SELECT id FROM expired)
	`, bookingID)

	detail, err := h.fetchBookingDetail(ctx, bookingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "BOOKING_NOT_FOUND", "Booking tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail booking.")
		return
	}

	userID := middleware.GetUserID(c)
	role := middleware.GetUserRole(c)
	if detail.UserID != userID && role != "admin" {
		pkg.RespondError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke booking ini.")
		return
	}

	pkg.RespondOK(c, gin.H{
		"booking":     detail,
		"server_time": time.Now().UTC(),
	})
}

func (h *Handler) CancelBooking(c *gin.Context) {
	bookingID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || bookingID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID booking tidak valid.")
		return
	}

	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	tx, err := h.db.Begin(ctx)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi pembatalan.")
		return
	}
	defer tx.Rollback(ctx)

	var ownerID int64
	var status string
	err = tx.QueryRow(ctx, `
		SELECT user_id, status FROM bookings WHERE id = $1 FOR UPDATE
	`, bookingID).Scan(&ownerID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "BOOKING_NOT_FOUND", "Booking tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa booking.")
		return
	}

	if ownerID != userID {
		pkg.RespondError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke booking ini.")
		return
	}
	if status != "pending" {
		pkg.RespondError(c, http.StatusConflict, "BOOKING_FINAL", "Hanya booking berstatus pending yang dapat dibatalkan.")
		return
	}

	if _, err := tx.Exec(ctx, `UPDATE bookings SET status = 'expired' WHERE id = $1`, bookingID); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membatalkan booking.")
		return
	}
	if _, err := tx.Exec(ctx, `DELETE FROM booking_seats WHERE booking_id = $1`, bookingID); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membebaskan kursi.")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan pembatalan.")
		return
	}

	middleware.LogEvent("booking_cancelled", map[string]any{
		"booking_id": bookingID,
		"user_id":    userID,
	})

	pkg.RespondOK(c, gin.H{"status": "expired", "message": "Booking dibatalkan dan kursi telah dibebaskan."})
}

func (h *Handler) ListMyBookings(c *gin.Context) {
	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	// Lazy expire any overdue pending bookings for this user
	_, _ = h.db.Exec(ctx, `
		WITH expired AS (
			UPDATE bookings
			SET status = 'expired'
			WHERE user_id = $1 AND status = 'pending' AND expires_at < now()
			RETURNING id
		)
		DELETE FROM booking_seats WHERE booking_id IN (SELECT id FROM expired)
	`, userID)

	rows, err := h.db.Query(ctx, `
		SELECT b.id, b.booking_code, b.showtime_id, b.total_price, b.status,
		       b.qr_token, b.is_used, b.used_at, b.expires_at, b.paid_at, b.created_at,
		       m.id, m.title, m.poster_url, ci.name, ci.city, st.name, s.start_time, s.end_time,
		       COALESCE(
		           (SELECT array_agg(se.row_label || se.seat_number::text ORDER BY length(se.row_label), se.row_label, se.seat_number)
		            FROM booking_seats bs
		            JOIN seats se ON se.id = bs.seat_id
		            WHERE bs.booking_id = b.id),
		           ARRAY[]::text[]
		       ) AS seat_labels
		FROM bookings b
		JOIN showtimes s ON s.id = b.showtime_id
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE b.user_id = $1
		ORDER BY b.created_at DESC
		LIMIT 50
	`, userID)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil riwayat pesanan.")
		return
	}
	defer rows.Close()

	type myBookingItem struct {
		ID          int64      `json:"id"`
		BookingCode string     `json:"booking_code"`
		ShowtimeID  int64      `json:"showtime_id"`
		TotalPrice  int64      `json:"total_price"`
		Status      string     `json:"status"`
		QRToken     *string    `json:"qr_token,omitempty"`
		IsUsed      bool       `json:"is_used"`
		UsedAt      *time.Time `json:"used_at"`
		ExpiresAt   time.Time  `json:"expires_at"`
		PaidAt      *time.Time `json:"paid_at"`
		CreatedAt   time.Time  `json:"created_at"`
		MovieID     int64      `json:"movie_id"`
		MovieTitle  string     `json:"movie_title"`
		PosterURL   string     `json:"poster_url"`
		CinemaName  string     `json:"cinema_name"`
		City        string     `json:"city"`
		StudioName  string     `json:"studio_name"`
		StartTime   time.Time  `json:"start_time"`
		EndTime     time.Time  `json:"end_time"`
		SeatLabels  []string   `json:"seat_labels"`
	}

	items := make([]myBookingItem, 0)
	for rows.Next() {
		var it myBookingItem
		if err := rows.Scan(
			&it.ID, &it.BookingCode, &it.ShowtimeID, &it.TotalPrice, &it.Status,
			&it.QRToken, &it.IsUsed, &it.UsedAt, &it.ExpiresAt, &it.PaidAt, &it.CreatedAt,
			&it.MovieID, &it.MovieTitle, &it.PosterURL, &it.CinemaName, &it.City, &it.StudioName, &it.StartTime, &it.EndTime,
			&it.SeatLabels,
		); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca riwayat pesanan.")
			return
		}
		if it.Status != "paid" {
			it.QRToken = nil
		}
		items = append(items, it)
	}

	pkg.RespondOK(c, gin.H{"bookings": items})
}

// ExpirePendingBookings atomically expires overdue pending bookings and frees their seats.
// Uses PostgreSQL advisory lock so multiple backend replicas never collide.
func ExpirePendingBookings(ctx context.Context, db *pgxpool.Pool) (int, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var acquired bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(9402026)`).Scan(&acquired); err != nil {
		return 0, err
	}
	if !acquired {
		return 0, nil
	}

	rows, err := tx.Query(ctx, `
		UPDATE bookings
		SET status = 'expired'
		WHERE status = 'pending' AND expires_at < now()
		RETURNING id
	`)
	if err != nil {
		return 0, err
	}
	var expiredIDs []int64
	for rows.Next() {
		var id int64
		if scanErr := rows.Scan(&id); scanErr == nil {
			expiredIDs = append(expiredIDs, id)
		}
	}
	rows.Close()

	if len(expiredIDs) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM booking_seats WHERE booking_id = ANY($1)`, expiredIDs); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	if len(expiredIDs) > 0 {
		middleware.LogEvent("bookings_auto_expired", map[string]any{
			"count":       len(expiredIDs),
			"booking_ids": expiredIDs,
		})
	}
	return len(expiredIDs), nil
}
