package movies

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewHandler(db *pgxpool.Pool, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

type Movie struct {
	ID                    int64     `json:"id"`
	TMDBID                int64     `json:"tmdb_id"`
	Title                 string    `json:"title"`
	Overview              string    `json:"overview"`
	PosterURL             string    `json:"poster_url"`
	BackdropURL           string    `json:"backdrop_url"`
	TrailerKey            string    `json:"trailer_key"`
	DurationMins          int       `json:"duration_mins"`
	Rating                float64   `json:"rating"`
	ReleaseDate           *string   `json:"release_date"`
	Status                string    `json:"status"`
	SyncedAt              time.Time `json:"synced_at"`
	UpcomingShowtimeCount int       `json:"upcoming_showtime_count"`
}

func (h *Handler) ListMovies(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	where := []string{"m.status != 'archived'"}
	args := []any{}
	argIdx := 1

	switch status {
	case "now_playing":
		// PRD US-C2: Now Playing = film yang punya minimal 1 jadwal mendatang
		where = append(where, `EXISTS (SELECT 1 FROM showtimes s WHERE s.movie_id = m.id AND s.start_time > now())`)
	case "coming_soon":
		where = append(where, `m.status = 'coming_soon'`)
	case "all", "":
		// include all non-archived
	default:
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Parameter status harus 'now_playing', 'coming_soon', atau kosong.")
		return
	}

	if q != "" {
		where = append(where, fmt.Sprintf(`(m.title ILIKE $%d OR m.overview ILIKE $%d)`, argIdx, argIdx))
		args = append(args, "%"+q+"%")
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM movies m WHERE %s`, whereClause)
	if err := h.db.QueryRow(c.Request.Context(), countSQL, args...).Scan(&total); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghitung daftar film.")
		return
	}

	querySQL := fmt.Sprintf(`
		SELECT m.id, m.tmdb_id, m.title, m.overview, m.poster_url, m.backdrop_url,
		       m.trailer_key, m.duration_mins, m.rating::float8,
		       to_char(m.release_date, 'YYYY-MM-DD') AS release_date,
		       m.status, m.synced_at,
		       (SELECT COUNT(*) FROM showtimes s WHERE s.movie_id = m.id AND s.start_time > now())::int AS upcoming_count
		FROM movies m
		WHERE %s
		ORDER BY upcoming_count DESC, m.rating DESC, m.id ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := h.db.Query(c.Request.Context(), querySQL, args...)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil daftar film.")
		return
	}
	defer rows.Close()

	movies := make([]Movie, 0)
	for rows.Next() {
		var m Movie
		if err := rows.Scan(
			&m.ID, &m.TMDBID, &m.Title, &m.Overview, &m.PosterURL, &m.BackdropURL,
			&m.TrailerKey, &m.DurationMins, &m.Rating, &m.ReleaseDate, &m.Status, &m.SyncedAt,
			&m.UpcomingShowtimeCount,
		); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca data film.")
			return
		}
		movies = append(movies, m)
	}

	pkg.RespondOK(c, gin.H{
		"movies": movies,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + limit - 1) / limit,
		},
	})
}

func (h *Handler) GetMovie(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID film tidak valid.")
		return
	}

	var m Movie
	err = h.db.QueryRow(c.Request.Context(), `
		SELECT m.id, m.tmdb_id, m.title, m.overview, m.poster_url, m.backdrop_url,
		       m.trailer_key, m.duration_mins, m.rating::float8,
		       to_char(m.release_date, 'YYYY-MM-DD') AS release_date,
		       m.status, m.synced_at,
		       (SELECT COUNT(*) FROM showtimes s WHERE s.movie_id = m.id AND s.start_time > now())::int AS upcoming_count
		FROM movies m
		WHERE m.id = $1
	`, id).Scan(
		&m.ID, &m.TMDBID, &m.Title, &m.Overview, &m.PosterURL, &m.BackdropURL,
		&m.TrailerKey, &m.DurationMins, &m.Rating, &m.ReleaseDate, &m.Status, &m.SyncedAt,
		&m.UpcomingShowtimeCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "MOVIE_NOT_FOUND", "Film tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil detail film.")
		return
	}

	pkg.RespondOK(c, gin.H{"movie": m})
}

type ShowtimeSlot struct {
	ID             int64     `json:"id"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Price          int64     `json:"price"`
	TotalSeats     int       `json:"total_seats"`
	AvailableSeats int       `json:"available_seats"`
}

type StudioShowtimes struct {
	StudioID   int64          `json:"studio_id"`
	StudioName string         `json:"studio_name"`
	Showtimes  []ShowtimeSlot `json:"showtimes"`
}

type CinemaShowtimes struct {
	CinemaID   int64             `json:"cinema_id"`
	CinemaName string            `json:"cinema_name"`
	City       string            `json:"city"`
	Address    string            `json:"address"`
	Studios    []StudioShowtimes `json:"studios"`
}

func (h *Handler) GetMovieShowtimes(c *gin.Context) {
	movieID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || movieID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID film tidak valid.")
		return
	}

	city := strings.TrimSpace(c.Query("city"))
	cinemaIDStr := strings.TrimSpace(c.Query("cinema_id"))
	dateStr := strings.TrimSpace(c.Query("date"))

	where := []string{"s.movie_id = $1", "s.start_time > now()"}
	args := []any{movieID}
	argIdx := 2

	if city != "" {
		where = append(where, fmt.Sprintf("LOWER(ci.city) = LOWER($%d)", argIdx))
		args = append(args, city)
		argIdx++
	}
	if cinemaIDStr != "" {
		cid, err := strconv.ParseInt(cinemaIDStr, 10, 64)
		if err != nil || cid <= 0 {
			pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Parameter cinema_id tidak valid.")
			return
		}
		where = append(where, fmt.Sprintf("ci.id = $%d", argIdx))
		args = append(args, cid)
		argIdx++
	}
	if dateStr != "" {
		parsedDate, err := time.ParseInLocation("2006-01-02", dateStr, pkg.WIBLocation)
		if err != nil {
			pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Format tanggal harus YYYY-MM-DD (WIB).")
			return
		}
		dayStartUTC := parsedDate.UTC()
		dayEndUTC := parsedDate.AddDate(0, 0, 1).UTC()
		where = append(where, fmt.Sprintf("s.start_time >= $%d AND s.start_time < $%d", argIdx, argIdx+1))
		args = append(args, dayStartUTC, dayEndUTC)
		argIdx += 2
	}

	query := fmt.Sprintf(`
		SELECT
			ci.id, ci.name, ci.city, ci.address,
			st.id, st.name,
			s.id, s.start_time, s.end_time, s.price,
			(SELECT COUNT(*) FROM seats se WHERE se.studio_id = st.id AND se.is_active = TRUE)::int AS total_seats,
			(
				(SELECT COUNT(*) FROM seats se WHERE se.studio_id = st.id AND se.is_active = TRUE) -
				(SELECT COUNT(*) FROM booking_seats bs
				 JOIN bookings b ON b.id = bs.booking_id
				 WHERE bs.showtime_id = s.id
				   AND (b.status = 'paid' OR (b.status = 'pending' AND b.expires_at > now())))
			)::int AS available_seats
		FROM showtimes s
		JOIN studios st ON st.id = s.studio_id
		JOIN cinemas ci ON ci.id = st.cinema_id
		WHERE %s
		ORDER BY ci.city, ci.name, st.name, s.start_time ASC
	`, strings.Join(where, " AND "))

	rows, err := h.db.Query(c.Request.Context(), query, args...)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengambil jadwal tayang.")
		return
	}
	defer rows.Close()

	cinemaMap := make(map[int64]*CinemaShowtimes)
	cinemaOrder := make([]int64, 0)
	studioMap := make(map[int64]*StudioShowtimes)

	for rows.Next() {
		var cID, stID, sID, price int64
		var cName, cCity, cAddr, stName string
		var startT, endT time.Time
		var totalSeats, availSeats int
		if err := rows.Scan(
			&cID, &cName, &cCity, &cAddr,
			&stID, &stName,
			&sID, &startT, &endT, &price,
			&totalSeats, &availSeats,
		); err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses jadwal tayang.")
			return
		}
		if availSeats < 0 {
			availSeats = 0
		}

		cg, ok := cinemaMap[cID]
		if !ok {
			cg = &CinemaShowtimes{
				CinemaID:   cID,
				CinemaName: cName,
				City:       cCity,
				Address:    cAddr,
				Studios:    make([]StudioShowtimes, 0),
			}
			cinemaMap[cID] = cg
			cinemaOrder = append(cinemaOrder, cID)
		}

		sg, ok := studioMap[stID]
		if !ok {
			cg.Studios = append(cg.Studios, StudioShowtimes{
				StudioID:   stID,
				StudioName: stName,
				Showtimes:  make([]ShowtimeSlot, 0),
			})
			sg = &cg.Studios[len(cg.Studios)-1]
			studioMap[stID] = sg
		}

		sg.Showtimes = append(sg.Showtimes, ShowtimeSlot{
			ID:             sID,
			StartTime:      startT,
			EndTime:        endT,
			Price:          price,
			TotalSeats:     totalSeats,
			AvailableSeats: availSeats,
		})
	}

	cinemas := make([]CinemaShowtimes, 0, len(cinemaOrder))
	for _, cid := range cinemaOrder {
		cinemas = append(cinemas, *cinemaMap[cid])
	}

	pkg.RespondOK(c, gin.H{"cinemas": cinemas})
}

type tmdbListResponse struct {
	Results []struct {
		ID           int64   `json:"id"`
		Title        string  `json:"title"`
		Overview     string  `json:"overview"`
		PosterPath   string  `json:"poster_path"`
		BackdropPath string  `json:"backdrop_path"`
		VoteAverage  float64 `json:"vote_average"`
		ReleaseDate  string  `json:"release_date"`
	} `json:"results"`
}

type tmdbDetailResponse struct {
	Runtime int `json:"runtime"`
	Videos  struct {
		Results []struct {
			Key      string `json:"key"`
			Site     string `json:"site"`
			Type     string `json:"type"`
			Official bool   `json:"official"`
		} `json:"results"`
	} `json:"videos"`
}

// SyncTMDB pulls now_playing & upcoming from TMDB when TMDB_API_KEY is configured,
// or refreshes timestamps / confirms local catalog when running in offline/no-key mode.
func (h *Handler) SyncTMDB(ctx context.Context) (int, string, error) {
	if strings.TrimSpace(h.cfg.TMDBAPIKey) == "" {
		tag, err := h.db.Exec(ctx, `UPDATE movies SET synced_at = now() WHERE status != 'archived'`)
		if err != nil {
			return 0, "local", err
		}
		return int(tag.RowsAffected()), "local_catalog", nil
	}

	client := &http.Client{Timeout: 10 * time.Second}
	endpoints := []struct {
		url    string
		status string
	}{
		{fmt.Sprintf("https://api.themoviedb.org/3/movie/now_playing?region=ID&language=id-ID&page=1&api_key=%s", h.cfg.TMDBAPIKey), "now_playing"},
		{fmt.Sprintf("https://api.themoviedb.org/3/movie/upcoming?region=ID&language=id-ID&page=1&api_key=%s", h.cfg.TMDBAPIKey), "coming_soon"},
	}

	synced := 0
	for _, ep := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.url, nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			return synced, "tmdb", fmt.Errorf("tmdb fetch %s: %w", ep.status, err)
		}
		var list tmdbListResponse
		err = json.NewDecoder(resp.Body).Decode(&list)
		resp.Body.Close()
		if err != nil || resp.StatusCode >= 400 {
			return synced, "tmdb", fmt.Errorf("tmdb status %d", resp.StatusCode)
		}

		maxItems := 12
		if len(list.Results) < maxItems {
			maxItems = len(list.Results)
		}

		for i := 0; i < maxItems; i++ {
			item := list.Results[i]
			duration := 120
			trailerKey := ""

			detailURL := fmt.Sprintf("https://api.themoviedb.org/3/movie/%d?append_to_response=videos&api_key=%s", item.ID, h.cfg.TMDBAPIKey)
			dReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, detailURL, nil)
			if dResp, dErr := client.Do(dReq); dErr == nil {
				var det tmdbDetailResponse
				if json.NewDecoder(dResp.Body).Decode(&det) == nil {
					if det.Runtime > 0 {
						duration = det.Runtime
					}
					for _, v := range det.Videos.Results {
						if strings.EqualFold(v.Site, "YouTube") && strings.EqualFold(v.Type, "Trailer") {
							trailerKey = v.Key
							if v.Official {
								break
							}
						}
					}
				}
				dResp.Body.Close()
			}

			posterURL := ""
			if item.PosterPath != "" {
				posterURL = "https://image.tmdb.org/t/p/w500" + item.PosterPath
			}
			backdropURL := ""
			if item.BackdropPath != "" {
				backdropURL = "https://image.tmdb.org/t/p/w1280" + item.BackdropPath
			}

			var relDate *string
			if item.ReleaseDate != "" {
				relDate = &item.ReleaseDate
			}

			_, err := h.db.Exec(ctx, `
				INSERT INTO movies (tmdb_id, title, overview, poster_url, backdrop_url, trailer_key, duration_mins, rating, release_date, status, synced_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::date, $10, now())
				ON CONFLICT (tmdb_id) DO UPDATE SET
					title = EXCLUDED.title,
					overview = CASE WHEN EXCLUDED.overview <> '' THEN EXCLUDED.overview ELSE movies.overview END,
					poster_url = CASE WHEN EXCLUDED.poster_url <> '' THEN EXCLUDED.poster_url ELSE movies.poster_url END,
					backdrop_url = CASE WHEN EXCLUDED.backdrop_url <> '' THEN EXCLUDED.backdrop_url ELSE movies.backdrop_url END,
					trailer_key = CASE WHEN EXCLUDED.trailer_key <> '' THEN EXCLUDED.trailer_key ELSE movies.trailer_key END,
					duration_mins = EXCLUDED.duration_mins,
					rating = EXCLUDED.rating,
					status = EXCLUDED.status,
					synced_at = now()
			`, item.ID, item.Title, item.Overview, posterURL, backdropURL, trailerKey, duration, item.VoteAverage, relDate, ep.status)
			if err == nil {
				synced++
			}
			time.Sleep(80 * time.Millisecond) // respect TMDB rate limit
		}
	}
	return synced, "tmdb", nil
}

func (h *Handler) AdminSyncMovies(c *gin.Context) {
	synced, source, err := h.SyncTMDB(c.Request.Context())
	if err != nil {
		pkg.RespondError(c, http.StatusBadGateway, "TMDB_SYNC_FAILED", "Gagal melakukan sinkronisasi dengan TMDB: "+err.Error())
		return
	}
	msg := fmt.Sprintf("Sinkronisasi selesai (%d film diperbarui).", synced)
	if source == "local_catalog" {
		msg = fmt.Sprintf("TMDB_API_KEY tidak diisi; menggunakan katalog lokal terkurasi (%d film disegarkan).", synced)
	}
	pkg.RespondOK(c, gin.H{
		"synced_count": synced,
		"source":       source,
		"message":      msg,
	})
}
