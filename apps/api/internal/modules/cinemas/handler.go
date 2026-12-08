package cinemas

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cinetix/api/internal/database"
	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

type Cinema struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	City        string    `json:"city"`
	Address     string    `json:"address"`
	IsCore      bool      `json:"is_core"`
	StudioCount int       `json:"studio_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type Studio struct {
	ID        int64     `json:"id"`
	CinemaID  int64     `json:"cinema_id"`
	Name      string    `json:"name"`
	TotalRows int       `json:"total_rows"`
	TotalCols int       `json:"total_cols"`
	IsCore    bool      `json:"is_core"`
	SeatCount int       `json:"seat_count"`
	CreatedAt time.Time `json:"created_at"`
}

type Seat struct {
	ID              int64   `json:"id"`
	StudioID        int64   `json:"studio_id"`
	RowLabel        string  `json:"row_label"`
	SeatNumber      int     `json:"seat_number"`
	Type            string  `json:"type"`
	PriceMultiplier float64 `json:"price_multiplier"`
	IsActive        bool    `json:"is_active"`
}

func (h *Handler) ListCinemas(c *gin.Context) {
	city := strings.TrimSpace(c.Query("city"))

	var rows pgx.Rows
	var err error
	if city != "" {
		rows, err = h.db.Query(c.Request.Context(), `
			SELECT ci.id, ci.name, ci.city, ci.address, ci.is_core,
			       (SELECT COUNT(*) FROM studios s WHERE s.cinema_id = ci.id)::int AS studio_count,
			       ci.created_at
			FROM cinemas ci
			WHERE LOWER(ci.city) = LOWER($1)
			ORDER BY ci.city, ci.name
		`, city)
	} else {
		rows, err = h.db.Query(c.Request.Context(), `
			SELECT ci.id, ci.name, ci.city, ci.address, ci.is_core,
			       (SELECT COUNT(*) FROM studios s WHERE s.cinema_id = ci.id)::int AS studio_count,
			       ci.created_at
			FROM cinemas ci
			ORDER BY ci.city, ci.name
		`)
	}
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar bioskop.")
		return
	}
	defer rows.Close()

	cinemas := make([]Cinema, 0)
	for rows.Next() {
		var ci Cinema
		if err := rows.Scan(&ci.ID, &ci.Name, &ci.City, &ci.Address, &ci.IsCore, &ci.StudioCount, &ci.CreatedAt); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca data bioskop.")
			return
		}
		cinemas = append(cinemas, ci)
	}

	cityRows, err := h.db.Query(c.Request.Context(), `SELECT DISTINCT city FROM cinemas ORDER BY city`)
	cities := make([]string, 0)
	if err == nil {
		defer cityRows.Close()
		for cityRows.Next() {
			var ct string
			if cityRows.Scan(&ct) == nil {
				cities = append(cities, ct)
			}
		}
	}

	pkg.RespondOK(c, gin.H{"cinemas": cinemas, "cities": cities})
}

type cinemaReq struct {
	Name    string `json:"name" binding:"required,min=2,max=120"`
	City    string `json:"city" binding:"required,min=2,max=80"`
	Address string `json:"address" binding:"required,min=5,max=255"`
}

func (h *Handler) AdminCreateCinema(c *gin.Context) {
	var req cinemaReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nama, kota, dan alamat bioskop wajib diisi.")
		return
	}

	var ci Cinema
	err := h.db.QueryRow(c.Request.Context(), `
		INSERT INTO cinemas (name, city, address, is_core)
		VALUES ($1, $2, $3, FALSE)
		RETURNING id, name, city, address, is_core, 0, created_at
	`, strings.TrimSpace(req.Name), strings.TrimSpace(req.City), strings.TrimSpace(req.Address)).
		Scan(&ci.ID, &ci.Name, &ci.City, &ci.Address, &ci.IsCore, &ci.StudioCount, &ci.CreatedAt)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambah bioskop.")
		return
	}
	pkg.RespondCreated(c, gin.H{"cinema": ci})
}

func (h *Handler) AdminUpdateCinema(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID bioskop tidak valid.")
		return
	}
	var req cinemaReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nama, kota, dan alamat bioskop wajib diisi.")
		return
	}

	var ci Cinema
	err = h.db.QueryRow(c.Request.Context(), `
		UPDATE cinemas
		SET name = $1, city = $2, address = $3
		WHERE id = $4
		RETURNING id, name, city, address, is_core,
		          (SELECT COUNT(*) FROM studios s WHERE s.cinema_id = cinemas.id)::int,
		          created_at
	`, strings.TrimSpace(req.Name), strings.TrimSpace(req.City), strings.TrimSpace(req.Address), id).
		Scan(&ci.ID, &ci.Name, &ci.City, &ci.Address, &ci.IsCore, &ci.StudioCount, &ci.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "CINEMA_NOT_FOUND", "Bioskop tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui bioskop.")
		return
	}
	pkg.RespondOK(c, gin.H{"cinema": ci})
}

func (h *Handler) AdminDeleteCinema(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID bioskop tidak valid.")
		return
	}

	var isCore bool
	err = h.db.QueryRow(c.Request.Context(), `SELECT is_core FROM cinemas WHERE id = $1`, id).Scan(&isCore)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "CINEMA_NOT_FOUND", "Bioskop tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa bioskop.")
		return
	}

	if middleware.GetIsDemo(c) && isCore {
		pkg.RespondError(c, http.StatusForbidden, "DEMO_PROTECTED", "Akun demo admin tidak dapat menghapus data bioskop utama.")
		return
	}

	_, err = h.db.Exec(c.Request.Context(), `DELETE FROM cinemas WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			pkg.RespondError(c, http.StatusConflict, "CINEMA_IN_USE", "Bioskop memiliki jadwal atau transaksi aktif dan tidak dapat dihapus.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus bioskop.")
		return
	}
	pkg.RespondOK(c, gin.H{"deleted": true})
}

func (h *Handler) AdminListStudios(c *gin.Context) {
	cinemaID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || cinemaID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID bioskop tidak valid.")
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
		SELECT st.id, st.cinema_id, st.name, st.total_rows, st.total_cols, st.is_core,
		       (SELECT COUNT(*) FROM seats se WHERE se.studio_id = st.id)::int AS seat_count,
		       st.created_at
		FROM studios st
		WHERE st.cinema_id = $1
		ORDER BY st.name
	`, cinemaID)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat studio.")
		return
	}
	defer rows.Close()

	studios := make([]Studio, 0)
	for rows.Next() {
		var st Studio
		if err := rows.Scan(&st.ID, &st.CinemaID, &st.Name, &st.TotalRows, &st.TotalCols, &st.IsCore, &st.SeatCount, &st.CreatedAt); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca studio.")
			return
		}
		studios = append(studios, st)
	}
	pkg.RespondOK(c, gin.H{"studios": studios})
}

type studioCreateReq struct {
	Name      string `json:"name" binding:"required,min=1,max=80"`
	TotalRows int    `json:"total_rows" binding:"required,min=1,max=26"`
	TotalCols int    `json:"total_cols" binding:"required,min=1,max=30"`
}

func (h *Handler) AdminCreateStudio(c *gin.Context) {
	cinemaID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || cinemaID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID bioskop tidak valid.")
		return
	}

	var req studioCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nama studio, total_rows (1-26), dan total_cols (1-30) wajib valid.")
		return
	}

	tx, err := h.db.Begin(c.Request.Context())
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi.")
		return
	}
	defer tx.Rollback(c.Request.Context())

	var st Studio
	err = tx.QueryRow(c.Request.Context(), `
		INSERT INTO studios (cinema_id, name, total_rows, total_cols, is_core)
		VALUES ($1, $2, $3, $4, FALSE)
		RETURNING id, cinema_id, name, total_rows, total_cols, is_core, created_at
	`, cinemaID, strings.TrimSpace(req.Name), req.TotalRows, req.TotalCols).
		Scan(&st.ID, &st.CinemaID, &st.Name, &st.TotalRows, &st.TotalCols, &st.IsCore, &st.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			pkg.RespondError(c, http.StatusConflict, "STUDIO_EXISTS", "Nama studio sudah ada di bioskop ini.")
			return
		}
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			pkg.RespondError(c, http.StatusNotFound, "CINEMA_NOT_FOUND", "Bioskop tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat studio.")
		return
	}

	if err := database.GenerateSeatsForStudio(c.Request.Context(), tx, st.ID, st.TotalRows, st.TotalCols); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat kursi studio.")
		return
	}
	st.SeatCount = st.TotalRows * st.TotalCols

	if err := tx.Commit(c.Request.Context()); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan studio.")
		return
	}

	pkg.RespondCreated(c, gin.H{"studio": st})
}

func (h *Handler) AdminUpdateStudio(c *gin.Context) {
	studioID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || studioID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID studio tidak valid.")
		return
	}

	var req studioCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Nama studio, total_rows (1-26), dan total_cols (1-30) wajib valid.")
		return
	}

	tx, err := h.db.Begin(c.Request.Context())
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi.")
		return
	}
	defer tx.Rollback(c.Request.Context())

	var curRows, curCols int
	err = tx.QueryRow(c.Request.Context(), `
		SELECT total_rows, total_cols FROM studios WHERE id = $1 FOR UPDATE
	`, studioID).Scan(&curRows, &curCols)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "STUDIO_NOT_FOUND", "Studio tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil data studio.")
		return
	}

	dimensionsChanged := curRows != req.TotalRows || curCols != req.TotalCols
	if dimensionsChanged {
		// PRD US-A1: Studio yang sudah punya jadwal mendatang tidak boleh diubah dimensinya.
		var hasUpcoming bool
		if err := tx.QueryRow(c.Request.Context(), `
			SELECT EXISTS(SELECT 1 FROM showtimes WHERE studio_id = $1 AND start_time > now())
		`, studioID).Scan(&hasUpcoming); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa jadwal studio.")
			return
		}
		if hasUpcoming {
			pkg.RespondError(c, http.StatusConflict, "STUDIO_HAS_UPCOMING_SHOWTIMES", "Dimensi studio tidak dapat diubah karena masih memiliki jadwal tayang mendatang.")
			return
		}

		// Also verify no historical bookings reference existing seats if we regenerate
		var hasBookings bool
		if err := tx.QueryRow(c.Request.Context(), `
			SELECT EXISTS(
				SELECT 1 FROM booking_seats bs
				JOIN seats s ON s.id = bs.seat_id
				WHERE s.studio_id = $1
			)
		`, studioID).Scan(&hasBookings); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa kursi studio.")
			return
		}
		if hasBookings {
			pkg.RespondError(c, http.StatusConflict, "STUDIO_SEATS_REFERENCED", "Dimensi studio tidak dapat diubah karena kursi sudah memiliki riwayat pemesanan.")
			return
		}

		if _, err := tx.Exec(c.Request.Context(), `DELETE FROM seats WHERE studio_id = $1`, studioID); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengatur ulang kursi.")
			return
		}
		if err := database.GenerateSeatsForStudio(c.Request.Context(), tx, studioID, req.TotalRows, req.TotalCols); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat ulang kursi.")
			return
		}
	}

	var st Studio
	err = tx.QueryRow(c.Request.Context(), `
		UPDATE studios
		SET name = $1, total_rows = $2, total_cols = $3
		WHERE id = $4
		RETURNING id, cinema_id, name, total_rows, total_cols, is_core,
		          (SELECT COUNT(*) FROM seats WHERE studio_id = $4)::int,
		          created_at
	`, strings.TrimSpace(req.Name), req.TotalRows, req.TotalCols, studioID).
		Scan(&st.ID, &st.CinemaID, &st.Name, &st.TotalRows, &st.TotalCols, &st.IsCore, &st.SeatCount, &st.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			pkg.RespondError(c, http.StatusConflict, "STUDIO_EXISTS", "Nama studio sudah digunakan di bioskop ini.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui studio.")
		return
	}

	if err := tx.Commit(c.Request.Context()); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan studio.")
		return
	}
	pkg.RespondOK(c, gin.H{"studio": st})
}

func (h *Handler) AdminDeleteStudio(c *gin.Context) {
	studioID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || studioID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID studio tidak valid.")
		return
	}

	var isCore bool
	err = h.db.QueryRow(c.Request.Context(), `SELECT is_core FROM studios WHERE id = $1`, studioID).Scan(&isCore)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "STUDIO_NOT_FOUND", "Studio tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa studio.")
		return
	}

	if middleware.GetIsDemo(c) && isCore {
		pkg.RespondError(c, http.StatusForbidden, "DEMO_PROTECTED", "Akun demo admin tidak dapat menghapus studio utama.")
		return
	}

	_, err = h.db.Exec(c.Request.Context(), `DELETE FROM studios WHERE id = $1`, studioID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			pkg.RespondError(c, http.StatusConflict, "STUDIO_IN_USE", "Studio memiliki jadwal atau pemesanan dan tidak dapat dihapus.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus studio.")
		return
	}
	pkg.RespondOK(c, gin.H{"deleted": true})
}

func (h *Handler) AdminListSeats(c *gin.Context) {
	studioID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || studioID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID studio tidak valid.")
		return
	}

	rows, err := h.db.Query(c.Request.Context(), `
		SELECT id, studio_id, row_label, seat_number, type, price_multiplier::float8, is_active
		FROM seats
		WHERE studio_id = $1
		ORDER BY length(row_label), row_label, seat_number
	`, studioID)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat kursi studio.")
		return
	}
	defer rows.Close()

	seats := make([]Seat, 0)
	for rows.Next() {
		var s Seat
		if err := rows.Scan(&s.ID, &s.StudioID, &s.RowLabel, &s.SeatNumber, &s.Type, &s.PriceMultiplier, &s.IsActive); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca kursi.")
			return
		}
		seats = append(seats, s)
	}
	pkg.RespondOK(c, gin.H{"seats": seats})
}

type seatPatchReq struct {
	Type            *string  `json:"type" binding:"omitempty,oneof=regular vip"`
	PriceMultiplier *float64 `json:"price_multiplier" binding:"omitempty,gt=0,lte=5"`
	IsActive        *bool    `json:"is_active"`
}

func (h *Handler) AdminUpdateSeat(c *gin.Context) {
	seatID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || seatID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID kursi tidak valid.")
		return
	}

	var req seatPatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Payload kursi tidak valid.")
		return
	}

	var cur Seat
	err = h.db.QueryRow(c.Request.Context(), `
		SELECT id, studio_id, row_label, seat_number, type, price_multiplier::float8, is_active
		FROM seats WHERE id = $1
	`, seatID).Scan(&cur.ID, &cur.StudioID, &cur.RowLabel, &cur.SeatNumber, &cur.Type, &cur.PriceMultiplier, &cur.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "SEAT_NOT_FOUND", "Kursi tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat kursi.")
		return
	}

	newType := cur.Type
	newMult := cur.PriceMultiplier
	newActive := cur.IsActive

	if req.Type != nil {
		newType = *req.Type
		if req.PriceMultiplier == nil {
			if newType == "vip" {
				newMult = 1.50
			} else {
				newMult = 1.00
			}
		}
	}
	if req.PriceMultiplier != nil {
		newMult = *req.PriceMultiplier
	}
	if req.IsActive != nil {
		newActive = *req.IsActive
	}

	err = h.db.QueryRow(c.Request.Context(), `
		UPDATE seats
		SET type = $1, price_multiplier = $2, is_active = $3
		WHERE id = $4
		RETURNING id, studio_id, row_label, seat_number, type, price_multiplier::float8, is_active
	`, newType, newMult, newActive, seatID).
		Scan(&cur.ID, &cur.StudioID, &cur.RowLabel, &cur.SeatNumber, &cur.Type, &cur.PriceMultiplier, &cur.IsActive)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui kursi.")
		return
	}

	pkg.RespondOK(c, gin.H{"seat": cur})
}
