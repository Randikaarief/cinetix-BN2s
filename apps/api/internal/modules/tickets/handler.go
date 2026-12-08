package tickets

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

type checkInReq struct {
	QRToken string `json:"qr_token" binding:"required,min=4,max=256"`
}

// IsWithinCheckInWindow returns true if checkTime is within [startTime - 2h, endTime].
func IsWithinCheckInWindow(checkTime, startTime, endTime time.Time) bool {
	openAt := startTime.Add(-2 * time.Hour)
	return !checkTime.Before(openAt) && !checkTime.After(endTime)
}

func (h *Handler) AdminCheckIn(c *gin.Context) {
	var req checkInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Kode QR atau kode booking wajib diisi.")
		return
	}

	token := strings.TrimSpace(req.QRToken)
	ctx := c.Request.Context()

	// Atomic check-in: marks is_used = true ONLY if paid, unused, and within valid showtime check-in window
	var bookingID int64
	var bookingCode, movieTitle, cinemaName, studioName string
	var startTime, endTime, usedAt time.Time

	err := h.db.QueryRow(ctx, `
		UPDATE bookings b
		SET is_used = TRUE, used_at = now()
		FROM showtimes s
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE b.showtime_id = s.id
		  AND (b.qr_token = $1 OR UPPER(b.booking_code) = UPPER($1))
		  AND b.status = 'paid'
		  AND b.is_used = FALSE
		  AND now() >= (s.start_time - interval '2 hours')
		  AND now() <= s.end_time
		RETURNING b.id, b.booking_code, b.used_at, m.title, ci.name, st.name, s.start_time, s.end_time
	`, token).Scan(&bookingID, &bookingCode, &usedAt, &movieTitle, &cinemaName, &studioName, &startTime, &endTime)

	if err == nil {
		seatRows, sErr := h.db.Query(ctx, `
			SELECT se.row_label || se.seat_number::text
			FROM booking_seats bs
			JOIN seats se ON se.id = bs.seat_id
			WHERE bs.booking_id = $1
			ORDER BY length(se.row_label), se.row_label, se.seat_number
		`, bookingID)
		seats := make([]string, 0)
		if sErr == nil {
			defer seatRows.Close()
			for seatRows.Next() {
				var lbl string
				if seatRows.Scan(&lbl) == nil {
					seats = append(seats, lbl)
				}
			}
		}

		middleware.LogEvent("ticket_checked_in", map[string]any{
			"booking_id":   bookingID,
			"booking_code": bookingCode,
			"admin_id":     middleware.GetUserID(c),
			"used_at":      usedAt,
		})

		pkg.RespondOK(c, gin.H{
			"result":       "VALID",
			"message":      "Tiket valid! Silakan masuk ke studio.",
			"booking_code": bookingCode,
			"movie_title":  movieTitle,
			"cinema_name":  cinemaName,
			"studio_name":  studioName,
			"start_time":   startTime,
			"end_time":     endTime,
			"used_at":      usedAt,
			"seats":        seats,
		})
		return
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memvalidasi tiket.")
		return
	}

	// 0 rows affected: inspect why check-in failed to give a precise response
	var status string
	var isUsed bool
	var prevUsedAt *time.Time
	var dCode, dMovie, dCinema, dStudio string
	var dStart, dEnd time.Time

	lookupErr := h.db.QueryRow(ctx, `
		SELECT b.booking_code, b.status, b.is_used, b.used_at,
		       m.title, ci.name, st.name, s.start_time, s.end_time
		FROM bookings b
		JOIN showtimes s ON s.id = b.showtime_id
		JOIN movies m ON m.id = s.movie_id
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE b.qr_token = $1 OR UPPER(b.booking_code) = UPPER($1)
		LIMIT 1
	`, token).Scan(&dCode, &status, &isUsed, &prevUsedAt, &dMovie, &dCinema, &dStudio, &dStart, &dEnd)

	if lookupErr != nil {
		pkg.RespondError(c, http.StatusNotFound, "TICKET_INVALID", "Tiket tidak valid atau tidak ditemukan.")
		return
	}

	if status != "paid" {
		pkg.RespondError(c, http.StatusUnprocessableEntity, "TICKET_UNPAID", "Tiket belum dibayar atau sudah kedaluwarsa.", gin.H{
			"booking_code": dCode,
			"status":       status,
		})
		return
	}

	if isUsed {
		usedStr := ""
		if prevUsedAt != nil {
			usedStr = prevUsedAt.In(pkg.WIBLocation).Format("02 Jan 2006 15:04:05 WIB")
		}
		pkg.RespondError(c, http.StatusConflict, "TICKET_ALREADY_USED", "Tiket sudah dipakai pada "+usedStr+".", gin.H{
			"booking_code": dCode,
			"movie_title":  dMovie,
			"cinema_name":  dCinema,
			"studio_name":  dStudio,
			"used_at":      prevUsedAt,
		})
		return
	}

	// Paid and unused, therefore outside valid check-in time window
	startWIB := dStart.In(pkg.WIBLocation).Format("02 Jan 2006 15:04 WIB")
	pkg.RespondError(c, http.StatusUnprocessableEntity, "NOT_TODAY_SHOWTIME", "Bukan jadwal hari ini / di luar jendela check-in (tayang "+startWIB+").", gin.H{
		"booking_code": dCode,
		"movie_title":  dMovie,
		"cinema_name":  dCinema,
		"studio_name":  dStudio,
		"start_time":   dStart,
		"end_time":     dEnd,
	})
}
