package showtimes

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const CleaningBufferMinutes = 15

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

// CalculateEndTime returns start_time + movie duration + 15 minutes cleaning buffer.
func CalculateEndTime(startTime time.Time, durationMins int) time.Time {
	return startTime.Add(time.Duration(durationMins+CleaningBufferMinutes) * time.Minute)
}

// IntervalsOverlap returns true when half-open intervals [startA, endA) and [startB, endB) overlap.
func IntervalsOverlap(startA, endA, startB, endB time.Time) bool {
	return startA.Before(endB) && endA.After(startB)
}

type SeatMapItem struct {
	ID              int64   `json:"id"`
	RowLabel        string  `json:"row_label"`
	SeatNumber      int     `json:"seat_number"`
	Type            string  `json:"type"`
	PriceMultiplier float64 `json:"price_multiplier"`
	SeatPrice       int64   `json:"seat_price"`
	IsActive        bool    `json:"is_active"`
	Status          string  `json:"status"` // available | locked | sold | disabled
}

type ShowtimeDetail struct {
	ID           int64     `json:"id"`
	MovieID      int64     `json:"movie_id"`
	MovieTitle   string    `json:"movie_title"`
	PosterURL    string    `json:"poster_url"`
	DurationMins int       `json:"duration_mins"`
	CinemaID     int64     `json:"cinema_id"`
	CinemaName   string    `json:"cinema_name"`
	City         string    `json:"city"`
	StudioID     int64     `json:"studio_id"`
	StudioName   string    `json:"studio_name"`
	TotalRows    int       `json:"total_rows"`
	TotalCols    int       `json:"total_cols"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	BasePrice    int64     `json:"base_price"`
}

func (h *Handler) GetShowtimeSeats(c *gin.Context) {
	showtimeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || showtimeID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID jadwal tidak valid.")
		return
	}

	ctx := c.Request.Context()

	// Lazy expiry cleanup for this showtime so freed seats are immediately accurate
	_, _ = h.db.Exec(ctx, `
		WITH expired AS (
			UPDATE bookings
			SET status = 'expired'
			WHERE showtime_id = $1 AND status = 'pending' AND expires_at < now()
			RETURNING id
		)
		DELETE FROM booking_seats
		WHERE booking_id IN (SELECT id FROM expired)
	`, showtimeID)

	var detail ShowtimeDetail
	err = h.db.QueryRow(ctx, `
		SELECT s.id, m.id, m.title, m.poster_url, m.duration_mins,
		       ci.id, ci.name, ci.city,
		       st.id, st.name, st.total_rows, st.total_cols,
		       s.start_time, s.end_time, s.price
		FROM showtimes s
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE s.id = $1
	`, showtimeID).Scan(
		&detail.ID, &detail.MovieID, &detail.MovieTitle, &detail.PosterURL, &detail.DurationMins,
		&detail.CinemaID, &detail.CinemaName, &detail.City,
		&detail.StudioID, &detail.StudioName, &detail.TotalRows, &detail.TotalCols,
		&detail.StartTime, &detail.EndTime, &detail.BasePrice,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "SHOWTIME_NOT_FOUND", "Jadwal tayang tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil detail jadwal.")
		return
	}

	// Single aggregate query to fetch all studio seats and their status for this showtime
	rows, err := h.db.Query(ctx, `
		SELECT se.id, se.row_label, se.seat_number, se.type, se.price_multiplier::float8, se.is_active,
		       CASE
		           WHEN se.is_active = FALSE THEN 'disabled'
		           WHEN b.status = 'paid' THEN 'sold'
		           WHEN b.status = 'pending' AND b.expires_at > now() THEN 'locked'
		           ELSE 'available'
		       END AS seat_status
		FROM seats se
		LEFT JOIN booking_seats bs ON bs.seat_id = se.id AND bs.showtime_id = $1
		LEFT JOIN bookings b ON b.id = bs.booking_id
		WHERE se.studio_id = $2
		ORDER BY length(se.row_label), se.row_label, se.seat_number
	`, showtimeID, detail.StudioID)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat peta kursi.")
		return
	}
	defer rows.Close()

	seats := make([]SeatMapItem, 0, detail.TotalRows*detail.TotalCols)
	for rows.Next() {
		var item SeatMapItem
		if err := rows.Scan(
			&item.ID, &item.RowLabel, &item.SeatNumber, &item.Type,
			&item.PriceMultiplier, &item.IsActive, &item.Status,
		); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses peta kursi.")
			return
		}
		item.SeatPrice = int64(math.Round(float64(detail.BasePrice) * item.PriceMultiplier))
		seats = append(seats, item)
	}

	pkg.RespondOK(c, gin.H{
		"showtime":    detail,
		"seats":       seats,
		"server_time": time.Now().UTC(),
	})
}

type AdminShowtimeItem struct {
	ID         int64     `json:"id"`
	MovieID    int64     `json:"movie_id"`
	MovieTitle string    `json:"movie_title"`
	StudioID   int64     `json:"studio_id"`
	StudioName string    `json:"studio_name"`
	CinemaID   int64     `json:"cinema_id"`
	CinemaName string    `json:"cinema_name"`
	City       string    `json:"city"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Price      int64     `json:"price"`
	PaidCount  int       `json:"paid_count"`
}

func (h *Handler) AdminListShowtimes(c *gin.Context) {
	studioIDStr := c.Query("studio_id")
	dateStr := c.Query("date")

	where := []string{"1=1"}
	args := []any{}
	idx := 1

	if studioIDStr != "" {
		sid, err := strconv.ParseInt(studioIDStr, 10, 64)
		if err != nil || sid <= 0 {
			pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "studio_id tidak valid.")
			return
		}
		where = append(where, fmt.Sprintf("s.studio_id = $%d", idx))
		args = append(args, sid)
		idx++
	}
	if dateStr != "" {
		parsedDate, err := time.ParseInLocation("2006-01-02", dateStr, pkg.WIBLocation)
		if err != nil {
			pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Format tanggal harus YYYY-MM-DD.")
			return
		}
		where = append(where, fmt.Sprintf("s.start_time >= $%d AND s.start_time < $%d", idx, idx+1))
		args = append(args, parsedDate.UTC(), parsedDate.AddDate(0, 0, 1).UTC())
		idx += 2
	}

	whereSQL := "true"
	if len(where) > 0 {
		whereSQL = ""
		for i, w := range where {
			if i > 0 {
				whereSQL += " AND "
			}
			whereSQL += w
		}
	}

	rows, err := h.db.Query(c.Request.Context(), fmt.Sprintf(`
		SELECT s.id, s.movie_id, m.title, s.studio_id, st.name, ci.id, ci.name, ci.city,
		       s.start_time, s.end_time, s.price,
		       (SELECT COUNT(*) FROM bookings b WHERE b.showtime_id = s.id AND b.status = 'paid')::int AS paid_count
		FROM showtimes s
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE %s
		ORDER BY s.start_time ASC
		LIMIT 200
	`, whereSQL), args...)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil daftar jadwal.")
		return
	}
	defer rows.Close()

	items := make([]AdminShowtimeItem, 0)
	for rows.Next() {
		var it AdminShowtimeItem
		if err := rows.Scan(
			&it.ID, &it.MovieID, &it.MovieTitle, &it.StudioID, &it.StudioName,
			&it.CinemaID, &it.CinemaName, &it.City,
			&it.StartTime, &it.EndTime, &it.Price, &it.PaidCount,
		); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca jadwal.")
			return
		}
		items = append(items, it)
	}
	pkg.RespondOK(c, gin.H{"showtimes": items})
}

type showtimeUpsertReq struct {
	MovieID   int64     `json:"movie_id" binding:"required,gt=0"`
	StudioID  int64     `json:"studio_id" binding:"required,gt=0"`
	StartTime time.Time `json:"start_time" binding:"required"`
	Price     int64     `json:"price" binding:"required,min=10000,max=2000000"`
}

func (h *Handler) AdminCreateShowtime(c *gin.Context) {
	var req showtimeUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Data jadwal tidak valid (movie_id, studio_id, start_time ISO8601, dan price wajib valid).")
		return
	}
	h.upsertShowtime(c, 0, req)
}

func (h *Handler) AdminUpdateShowtime(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID jadwal tidak valid.")
		return
	}
	var req showtimeUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Data jadwal tidak valid.")
		return
	}
	h.upsertShowtime(c, id, req)
}

func (h *Handler) upsertShowtime(c *gin.Context, showtimeID int64, req showtimeUpsertReq) {
	ctx := c.Request.Context()

	var durationMins int
	err := h.db.QueryRow(ctx, `SELECT duration_mins FROM movies WHERE id = $1`, req.MovieID).Scan(&durationMins)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "MOVIE_NOT_FOUND", "Film tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa film.")
		return
	}

	var studioExists bool
	if err := h.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM studios WHERE id = $1)`, req.StudioID).Scan(&studioExists); err != nil || !studioExists {
		pkg.RespondError(c, http.StatusNotFound, "STUDIO_NOT_FOUND", "Studio tidak ditemukan.")
		return
	}

	startUTC := req.StartTime.UTC()
	endUTC := CalculateEndTime(startUTC, durationMins)

	// Friendly application-level overlap check before hitting exclusion constraint
	var conflictID int64
	var conflictMovie string
	var conflictStart, conflictEnd time.Time
	err = h.db.QueryRow(ctx, `
		SELECT s.id, m.title, s.start_time, s.end_time
		FROM showtimes s
		JOIN movies m ON m.id = s.movie_id
		WHERE s.studio_id = $1
		  AND s.id <> $2
		  AND $3 < s.end_time
		  AND $4 > s.start_time
		ORDER BY s.start_time ASC
		LIMIT 1
	`, req.StudioID, showtimeID, startUTC, endUTC).Scan(&conflictID, &conflictMovie, &conflictStart, &conflictEnd)
	if err == nil {
		cStartWIB := conflictStart.In(pkg.WIBLocation).Format("02 Jan 2006 15:04 WIB")
		cEndWIB := conflictEnd.In(pkg.WIBLocation).Format("15:04 WIB")
		pkg.RespondError(
			c,
			http.StatusConflict,
			"SHOWTIME_CONFLICT",
			fmt.Sprintf("Jadwal bentrok dengan '%s' (%s - %s) di studio yang sama.", conflictMovie, cStartWIB, cEndWIB),
			gin.H{
				"conflicting_showtime_id": conflictID,
				"movie_title":             conflictMovie,
				"start_time":              conflictStart,
				"end_time":                conflictEnd,
			},
		)
		return
	}

	var id int64
	if showtimeID == 0 {
		err = h.db.QueryRow(ctx, `
			INSERT INTO showtimes (movie_id, studio_id, start_time, end_time, price)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`, req.MovieID, req.StudioID, startUTC, endUTC, req.Price).Scan(&id)
	} else {
		err = h.db.QueryRow(ctx, `
			UPDATE showtimes
			SET movie_id = $1, studio_id = $2, start_time = $3, end_time = $4, price = $5
			WHERE id = $6
			RETURNING id
		`, req.MovieID, req.StudioID, startUTC, endUTC, req.Price, showtimeID).Scan(&id)
	}

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "SHOWTIME_NOT_FOUND", "Jadwal tidak ditemukan.")
			return
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			pkg.RespondError(c, http.StatusConflict, "SHOWTIME_CONFLICT", "Jadwal bentrok dengan jadwal lain di studio yang sama (termasuk jeda bersih-bersih 15 menit).")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan jadwal.")
		return
	}

	resp := gin.H{
		"id":         id,
		"movie_id":   req.MovieID,
		"studio_id":  req.StudioID,
		"start_time": startUTC,
		"end_time":   endUTC,
		"price":      req.Price,
	}
	if showtimeID == 0 {
		pkg.RespondCreated(c, gin.H{"showtime": resp})
	} else {
		pkg.RespondOK(c, gin.H{"showtime": resp})
	}
}

func (h *Handler) AdminDeleteShowtime(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID jadwal tidak valid.")
		return
	}

	var hasPaid bool
	err = h.db.QueryRow(c.Request.Context(), `
		SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id = $1 AND status = 'paid')
	`, id).Scan(&hasPaid)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa status jadwal.")
		return
	}
	if hasPaid {
		pkg.RespondError(c, http.StatusConflict, "SHOWTIME_HAS_PAID_BOOKINGS", "Jadwal yang sudah memiliki booking terbayar (paid) tidak dapat dihapus.")
		return
	}

	tag, err := h.db.Exec(c.Request.Context(), `DELETE FROM showtimes WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			pkg.RespondError(c, http.StatusConflict, "SHOWTIME_IN_USE", "Jadwal masih terhubung dengan data booking.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus jadwal.")
		return
	}
	if tag.RowsAffected() == 0 {
		pkg.RespondError(c, http.StatusNotFound, "SHOWTIME_NOT_FOUND", "Jadwal tidak ditemukan.")
		return
	}
	pkg.RespondOK(c, gin.H{"deleted": true})
}
