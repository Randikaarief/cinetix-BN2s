package admin

import (
	"net/http"
	"time"

	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) GetSummaryReport(c *gin.Context) {
	ctx := c.Request.Context()

	var totalRevenue int64
	var paidBookings, ticketsSold, activeShowtimes int
	err := h.db.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT SUM(total_price) FROM bookings WHERE status = 'paid'), 0)::bigint,
			COALESCE((SELECT COUNT(*) FROM bookings WHERE status = 'paid'), 0)::int,
			COALESCE((SELECT COUNT(*) FROM booking_seats bs JOIN bookings b ON b.id = bs.booking_id WHERE b.status = 'paid'), 0)::int,
			COALESCE((SELECT COUNT(*) FROM showtimes WHERE start_time > now()), 0)::int
	`).Scan(&totalRevenue, &paidBookings, &ticketsSold, &activeShowtimes)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghitung ringkasan laporan.")
		return
	}

	// Calculate overall occupancy across showtimes that have bookings or upcoming/recent showtimes
	var totalCapacity int
	_ = h.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(st.total_rows * st.total_cols), 0)::int
		FROM showtimes s
		JOIN studios st ON st.id = s.studio_id
	`).Scan(&totalCapacity)

	occupancyRate := 0.0
	if totalCapacity > 0 {
		occupancyRate = float64(ticketsSold) / float64(totalCapacity) * 100.0
	}

	// Daily sales over last 7 days in WIB
	dailyRows, err := h.db.Query(ctx, `
		SELECT to_char(paid_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD') AS day,
		       COUNT(*)::int AS bookings_count,
		       COALESCE(SUM(total_price), 0)::bigint AS revenue
		FROM bookings
		WHERE status = 'paid'
		  AND paid_at >= now() - interval '7 days'
		GROUP BY day
		ORDER BY day ASC
	`)
	type dailySale struct {
		Date          string `json:"date"`
		BookingsCount int    `json:"bookings_count"`
		Revenue       int64  `json:"revenue"`
	}
	dailySales := make([]dailySale, 0)
	if err == nil {
		defer dailyRows.Close()
		for dailyRows.Next() {
			var d dailySale
			if dailyRows.Scan(&d.Date, &d.BookingsCount, &d.Revenue) == nil {
				dailySales = append(dailySales, d)
			}
		}
	}

	// Top movies by revenue
	movieRows, err := h.db.Query(ctx, `
		SELECT m.id, m.title,
		       COUNT(DISTINCT b.id)::int AS bookings_count,
		       COUNT(bs.id)::int AS tickets_sold,
		       COALESCE(SUM(bs.price), 0)::bigint AS revenue
		FROM movies m
		JOIN showtimes s ON s.movie_id = m.id
		JOIN bookings b ON b.showtime_id = s.id AND b.status = 'paid'
		JOIN booking_seats bs ON bs.booking_id = b.id
		GROUP BY m.id, m.title
		ORDER BY revenue DESC, tickets_sold DESC
		LIMIT 5
	`)
	type topMovie struct {
		MovieID       int64  `json:"movie_id"`
		Title         string `json:"title"`
		BookingsCount int    `json:"bookings_count"`
		TicketsSold   int    `json:"tickets_sold"`
		Revenue       int64  `json:"revenue"`
	}
	topMovies := make([]topMovie, 0)
	if err == nil {
		defer movieRows.Close()
		for movieRows.Next() {
			var tm topMovie
			if movieRows.Scan(&tm.MovieID, &tm.Title, &tm.BookingsCount, &tm.TicketsSold, &tm.Revenue) == nil {
				topMovies = append(topMovies, tm)
			}
		}
	}

	// Recent bookings
	recentRows, err := h.db.Query(ctx, `
		SELECT b.id, b.booking_code, u.name, m.title, b.total_price, b.status, b.is_used, b.created_at
		FROM bookings b
		JOIN users u ON u.id = b.user_id
		JOIN showtimes s ON s.id = b.showtime_id
		JOIN movies m ON m.id = s.movie_id
		ORDER BY b.created_at DESC
		LIMIT 10
	`)
	type recentBooking struct {
		ID           int64     `json:"id"`
		BookingCode  string    `json:"booking_code"`
		CustomerName string    `json:"customer_name"`
		MovieTitle   string    `json:"movie_title"`
		TotalPrice   int64     `json:"total_price"`
		Status       string    `json:"status"`
		IsUsed       bool      `json:"is_used"`
		CreatedAt    time.Time `json:"created_at"`
	}
	recentBookings := make([]recentBooking, 0)
	if err == nil {
		defer recentRows.Close()
		for recentRows.Next() {
			var rb recentBooking
			if recentRows.Scan(&rb.ID, &rb.BookingCode, &rb.CustomerName, &rb.MovieTitle, &rb.TotalPrice, &rb.Status, &rb.IsUsed, &rb.CreatedAt) == nil {
				recentBookings = append(recentBookings, rb)
			}
		}
	}

	pkg.RespondOK(c, gin.H{
		"summary": gin.H{
			"total_revenue":    totalRevenue,
			"paid_bookings":    paidBookings,
			"tickets_sold":     ticketsSold,
			"active_showtimes": activeShowtimes,
			"occupancy_rate":   occupancyRate,
		},
		"daily_sales":     dailySales,
		"top_movies":      topMovies,
		"recent_bookings": recentBookings,
	})
}
