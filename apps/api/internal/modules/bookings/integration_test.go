package bookings_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/database"
	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/modules/bookings"
	"github.com/cinetix/api/internal/modules/payments"
	"github.com/cinetix/api/internal/modules/showtimes"
	"github.com/cinetix/api/internal/modules/tickets"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupIntegrationRouter(t *testing.T) (*gin.Engine, *pgxpool.Pool, *config.Config, int64, int64) {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping real PostgreSQL integration test")
	}

	ctx := context.Background()
	cfg := config.Load()
	cfg.DatabaseURL = dbURL
	cfg.PaymentMode = "simulation"

	pool, err := database.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	if err := database.RunSeed(ctx, pool, cfg); err != nil {
		t.Fatalf("seed test db: %v", err)
	}

	var customerID, adminID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = 'demo.customer@cinetix.test'`).Scan(&customerID); err != nil {
		t.Fatalf("lookup customer: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = 'demo.admin@cinetix.test'`).Scan(&adminID); err != nil {
		t.Fatalf("lookup admin: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	bookingsH := bookings.NewHandler(pool)
	paymentsH := payments.NewHandler(pool, cfg)
	ticketsH := tickets.NewHandler(pool)
	showtimesH := showtimes.NewHandler(pool)

	v1 := r.Group("/api/v1")
	v1.GET("/showtimes/:id/seats", showtimesH.GetShowtimeSeats)

	authed := v1.Group("")
	authed.Use(middleware.RequireAuth(cfg))
	authed.POST("/bookings", bookingsH.CreateBooking)
	authed.POST("/bookings/:id/pay", paymentsH.PayBooking)
	authed.POST("/bookings/:id/cancel", bookingsH.CancelBooking)

	adminGrp := authed.Group("/admin")
	adminGrp.Use(middleware.RequireRole("admin"))
	adminGrp.POST("/showtimes", showtimesH.AdminCreateShowtime)
	adminGrp.POST("/checkin", ticketsH.AdminCheckIn)

	return r, pool, cfg, customerID, adminID
}

func authReq(t *testing.T, cfg *config.Config, uid int64, email, role, method, path string, body any) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	tok, err := middleware.IssueSessionToken(cfg, uid, email, role, true)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	return req
}

func TestIntegrationBookingConcurrencyAndLifecycle(t *testing.T) {
	r, pool, cfg, customerID, adminID := setupIntegrationRouter(t)
	defer pool.Close()
	ctx := context.Background()

	// Create an isolated test cinema + studio so seeded showtimes never collide
	var movieID, movieDuration int64
	if err := pool.QueryRow(ctx, `SELECT id, duration_mins FROM movies WHERE status = 'now_playing' LIMIT 1`).Scan(&movieID, &movieDuration); err != nil {
		t.Fatalf("select movie: %v", err)
	}

	var testCinemaID, testStudioID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO cinemas (name, city, address, is_core)
		VALUES ('Test Integration Cinema', 'Jakarta', 'Jl. Test No.1', FALSE)
		RETURNING id
	`).Scan(&testCinemaID); err != nil {
		t.Fatalf("insert test cinema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM bookings WHERE showtime_id IN (SELECT id FROM showtimes WHERE studio_id = $1)`, testStudioID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM cinemas WHERE id = $1`, testCinemaID)
	})

	if err := pool.QueryRow(ctx, `
		INSERT INTO studios (cinema_id, name, total_rows, total_cols, is_core)
		VALUES ($1, 'Studio Isolation', 4, 6, FALSE)
		RETURNING id
	`, testCinemaID).Scan(&testStudioID); err != nil {
		t.Fatalf("insert test studio: %v", err)
	}
	if err := database.GenerateSeatsForStudio(ctx, pool, testStudioID, 4, 6); err != nil {
		t.Fatalf("generate test seats: %v", err)
	}

	// Schedule showtime starting 30 minutes from now (valid check-in window!)
	var showtimeID int64
	start := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	end := showtimes.CalculateEndTime(start, int(movieDuration))
	if err := pool.QueryRow(ctx, `
		INSERT INTO showtimes (movie_id, studio_id, start_time, end_time, price)
		VALUES ($1, $2, $3, $4, 50000)
		RETURNING id
	`, movieID, testStudioID, start, end).Scan(&showtimeID); err != nil {
		t.Fatalf("insert test showtime: %v", err)
	}

	// Verify exact boundary sequential showtime succeeds via API, and 1-minute overlap returns 409
	seqReq := authReq(t, cfg, adminID, "demo.admin@cinetix.test", "admin", http.MethodPost, "/api/v1/admin/showtimes", map[string]any{
		"movie_id":   movieID,
		"studio_id":  testStudioID,
		"start_time": end, // exact boundary end_time!
		"price":      55000,
	})
	seqW := httptest.NewRecorder()
	r.ServeHTTP(seqW, seqReq)
	if seqW.Code != http.StatusCreated {
		t.Fatalf("expected 201 for exact boundary sequential showtime, got %d: %s", seqW.Code, seqW.Body.String())
	}

	overlapReq := authReq(t, cfg, adminID, "demo.admin@cinetix.test", "admin", http.MethodPost, "/api/v1/admin/showtimes", map[string]any{
		"movie_id":   movieID,
		"studio_id":  testStudioID,
		"start_time": end.Add(-1 * time.Minute),
		"price":      55000,
	})
	ovW := httptest.NewRecorder()
	r.ServeHTTP(ovW, overlapReq)
	if ovW.Code != http.StatusConflict {
		t.Fatalf("expected 409 for overlapping showtime, got %d: %s", ovW.Code, ovW.Body.String())
	}

	var seatID1, seatID2 int64
	if err := pool.QueryRow(ctx, `SELECT id FROM seats WHERE studio_id = $1 ORDER BY id LIMIT 1`, testStudioID).Scan(&seatID1); err != nil {
		t.Fatalf("select seat 1: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM seats WHERE studio_id = $1 AND id > $2 ORDER BY id LIMIT 1`, testStudioID, seatID1).Scan(&seatID2); err != nil {
		t.Fatalf("select seat 2: %v", err)
	}

	// 1. Concurrency test: 50 parallel POST /bookings targeting the exact same seat
	const workers = 50
	var successCount atomic.Int32
	var conflictCount atomic.Int32
	var wg sync.WaitGroup
	startBarrier := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-startBarrier
			req := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, "/api/v1/bookings", map[string]any{
				"showtime_id": showtimeID,
				"seat_ids":    []int64{seatID1},
			})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code == http.StatusCreated {
				successCount.Add(1)
			} else if w.Code == http.StatusConflict {
				conflictCount.Add(1)
			} else {
				t.Errorf("unexpected status code %d: %s", w.Code, w.Body.String())
			}
		}()
	}

	close(startBarrier)
	wg.Wait()

	if successCount.Load() != 1 || conflictCount.Load() != workers-1 {
		t.Fatalf("concurrency test failed: got %d created, %d conflicts (want 1 created, %d conflicts)",
			successCount.Load(), conflictCount.Load(), workers-1)
	}

	// 2. Role authorization check: customer hitting admin endpoint must return 403
	forbiddenReq := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, "/api/v1/admin/checkin", map[string]any{
		"qr_token": "invalid",
	})
	fw := httptest.NewRecorder()
	r.ServeHTTP(fw, forbiddenReq)
	if fw.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for customer calling admin endpoint, got %d", fw.Code)
	}

	// 3. Auto-expire test on seatID2
	req2 := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, "/api/v1/bookings", map[string]any{
		"showtime_id": showtimeID,
		"seat_ids":    []int64{seatID2},
	})
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201 for seat 2, got %d: %s", w2.Code, w2.Body.String())
	}

	var createResp struct {
		Data struct {
			Booking struct {
				ID int64 `json:"id"`
			} `json:"booking"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &createResp)
	booking2ID := createResp.Data.Booking.ID

	// Force expires_at into the past and verify ExpirePendingBookings frees seatID2
	if _, err := pool.Exec(ctx, `UPDATE bookings SET expires_at = now() - interval '1 minute' WHERE id = $1`, booking2ID); err != nil {
		t.Fatalf("backdate expires_at: %v", err)
	}

	// Pay after expire must fail with 409
	payReq := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, fmt.Sprintf("/api/v1/bookings/%d/pay", booking2ID), nil)
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, payReq)
	if pw.Code != http.StatusConflict {
		t.Fatalf("expected 409 paying expired booking, got %d: %s", pw.Code, pw.Body.String())
	}

	// Run background expiry job as well (should be idempotent)
	if _, err := bookings.ExpirePendingBookings(ctx, pool); err != nil {
		t.Fatalf("ExpirePendingBookings: %v", err)
	}

	// Seat 2 must now be free to book again!
	req2Retry := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, "/api/v1/bookings", map[string]any{
		"showtime_id": showtimeID,
		"seat_ids":    []int64{seatID2},
	})
	w2r := httptest.NewRecorder()
	r.ServeHTTP(w2r, req2Retry)
	if w2r.Code != http.StatusCreated {
		t.Fatalf("expected seat 2 to be released after expiry, got %d: %s", w2r.Code, w2r.Body.String())
	}

	var retryResp struct {
		Data struct {
			Booking struct {
				ID int64 `json:"id"`
			} `json:"booking"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w2r.Body.Bytes(), &retryResp)
	booking3ID := retryResp.Data.Booking.ID

	// 4. Pay booking 3 and test atomic check-in (first succeeds, second returns 409)
	pay3Req := authReq(t, cfg, customerID, "demo.customer@cinetix.test", "customer", http.MethodPost, fmt.Sprintf("/api/v1/bookings/%d/pay", booking3ID), nil)
	p3w := httptest.NewRecorder()
	r.ServeHTTP(p3w, pay3Req)
	if p3w.Code != http.StatusOK {
		t.Fatalf("expected 200 paying booking 3, got %d: %s", p3w.Code, p3w.Body.String())
	}

	var pay3Resp struct {
		Data struct {
			QRToken string `json:"qr_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(p3w.Body.Bytes(), &pay3Resp)

	ciReq1 := authReq(t, cfg, adminID, "demo.admin@cinetix.test", "admin", http.MethodPost, "/api/v1/admin/checkin", map[string]any{
		"qr_token": pay3Resp.Data.QRToken,
	})
	ciw1 := httptest.NewRecorder()
	r.ServeHTTP(ciw1, ciReq1)
	if ciw1.Code != http.StatusOK {
		t.Fatalf("expected 200 on first check-in, got %d: %s", ciw1.Code, ciw1.Body.String())
	}

	ciReq2 := authReq(t, cfg, adminID, "demo.admin@cinetix.test", "admin", http.MethodPost, "/api/v1/admin/checkin", map[string]any{
		"qr_token": pay3Resp.Data.QRToken,
	})
	ciw2 := httptest.NewRecorder()
	r.ServeHTTP(ciw2, ciReq2)
	if ciw2.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate check-in, got %d: %s", ciw2.Code, ciw2.Body.String())
	}
}
