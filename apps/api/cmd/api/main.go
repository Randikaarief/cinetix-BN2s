package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/database"
	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/modules/admin"
	"github.com/cinetix/api/internal/modules/auth"
	"github.com/cinetix/api/internal/modules/bookings"
	"github.com/cinetix/api/internal/modules/cinemas"
	"github.com/cinetix/api/internal/modules/movies"
	"github.com/cinetix/api/internal/modules/payments"
	"github.com/cinetix/api/internal/modules/showtimes"
	"github.com/cinetix/api/internal/modules/tickets"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	rootCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.Connect(rootCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := database.RunMigrations(rootCtx, pool); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
		log.Println("database migrations verified")
	}

	if cfg.AutoSeed {
		if err := database.RunSeed(rootCtx, pool, cfg); err != nil {
			log.Fatalf("database seed failed: %v", err)
		}
		log.Println("database seed verified")
	}

	// Initialize module handlers
	authH := auth.NewHandler(pool, cfg)
	moviesH := movies.NewHandler(pool, cfg)
	cinemasH := cinemas.NewHandler(pool)
	showtimesH := showtimes.NewHandler(pool)
	bookingsH := bookings.NewHandler(pool)
	paymentsH := payments.NewHandler(pool, cfg)
	ticketsH := tickets.NewHandler(pool)
	adminH := admin.NewHandler(pool)

	// Background job 1: Expire overdue pending bookings every 1 minute
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-rootCtx.Done():
				return
			case <-ticker.C:
				jobCtx, jobCancel := context.WithTimeout(rootCtx, 15*time.Second)
				_, _ = bookings.ExpirePendingBookings(jobCtx, pool)
				jobCancel()
			}
		}
	}()

	// Background job 2: Daily TMDB sync (every 24 hours)
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-rootCtx.Done():
				return
			case <-ticker.C:
				if cfg.TMDBAPIKey != "" {
					syncCtx, syncCancel := context.WithTimeout(rootCtx, 2*time.Minute)
					_, _, _ = moviesH.SyncTMDB(syncCtx)
					syncCancel()
				}
			}
		}
	}()

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	router.GET("/health", func(c *gin.Context) {
		ctx, pingCancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer pingCancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "db": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":       "ok",
			"service":      "cinetix-api",
			"payment_mode": cfg.PaymentMode,
			"time":         time.Now().UTC(),
		})
	})

	// OpenAPI / Swagger UI
	router.GET("/api/v1/openapi.yaml", func(c *gin.Context) {
		c.File("./docs/openapi.yaml")
	})
	router.GET("/swagger", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, `<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>CineTix API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      SwaggerUIBundle({ url: '/api/v1/openapi.yaml', dom_id: '#swagger-ui' });
    };
  </script>
</body>
</html>`)
	})

	// Rate limiters
	authLimiter := middleware.NewRateLimiter(30, 1*time.Minute)
	bookingLimiter := middleware.NewRateLimiter(120, 1*time.Minute)

	v1 := router.Group("/api/v1")
	{
		// Public auth endpoints
		v1.POST("/auth/register", authLimiter.Middleware(), authH.Register)
		v1.POST("/auth/login", authLimiter.Middleware(), authH.Login)
		v1.POST("/auth/demo", authLimiter.Middleware(), authH.DemoLogin)

		// Public discovery endpoints
		v1.GET("/movies", moviesH.ListMovies)
		v1.GET("/movies/:id", moviesH.GetMovie)
		v1.GET("/movies/:id/showtimes", moviesH.GetMovieShowtimes)
		v1.GET("/cinemas", cinemasH.ListCinemas)
		v1.GET("/showtimes/:id/seats", showtimesH.GetShowtimeSeats)

		// Midtrans Webhook (authenticated via SHA512 signature_key)
		v1.POST("/payments/midtrans/webhook", paymentsH.MidtransWebhook)

		// Authenticated endpoints
		authed := v1.Group("")
		authed.Use(middleware.RequireAuth(cfg))
		{
			authed.POST("/auth/logout", authH.Logout)
			authed.GET("/me", authH.Me)
			authed.GET("/me/bookings", bookingsH.ListMyBookings)

			authed.POST("/bookings", bookingLimiter.Middleware(), bookingsH.CreateBooking)
			authed.GET("/bookings/:id", bookingsH.GetBooking)
			authed.POST("/bookings/:id/pay", paymentsH.PayBooking)
			authed.POST("/bookings/:id/cancel", bookingsH.CancelBooking)

			// Admin-only endpoints
			adminGrp := authed.Group("/admin")
			adminGrp.Use(middleware.RequireRole("admin"))
			{
				adminGrp.POST("/cinemas", cinemasH.AdminCreateCinema)
				adminGrp.PUT("/cinemas/:id", cinemasH.AdminUpdateCinema)
				adminGrp.DELETE("/cinemas/:id", cinemasH.AdminDeleteCinema)

				adminGrp.GET("/cinemas/:id/studios", cinemasH.AdminListStudios)
				adminGrp.POST("/cinemas/:id/studios", cinemasH.AdminCreateStudio)
				adminGrp.PUT("/studios/:id", cinemasH.AdminUpdateStudio)
				adminGrp.DELETE("/studios/:id", cinemasH.AdminDeleteStudio)
				adminGrp.GET("/studios/:id/seats", cinemasH.AdminListSeats)
				adminGrp.PATCH("/seats/:id", cinemasH.AdminUpdateSeat)

				adminGrp.GET("/showtimes", showtimesH.AdminListShowtimes)
				adminGrp.POST("/showtimes", showtimesH.AdminCreateShowtime)
				adminGrp.PUT("/showtimes/:id", showtimesH.AdminUpdateShowtime)
				adminGrp.DELETE("/showtimes/:id", showtimesH.AdminDeleteShowtime)

				adminGrp.POST("/movies/sync", moviesH.AdminSyncMovies)
				adminGrp.POST("/checkin", ticketsH.AdminCheckIn)
				adminGrp.GET("/reports/summary", adminH.GetSummaryReport)
			}
		}
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("CineTix API listening on :%s (payment_mode=%s)", cfg.Port, cfg.PaymentMode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("CineTix API stopped")
}
