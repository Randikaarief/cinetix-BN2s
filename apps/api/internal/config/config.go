package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv               string
	Port                 string
	DatabaseURL          string
	JWTSecret            string
	JWTExpiry            time.Duration
	CookieSecure         bool
	CORSAllowedOrigins   []string
	TMDBAPIKey           string
	PaymentMode          string
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransIsProduction bool
	AutoMigrate          bool
	AutoSeed             bool
	DemoCustomerPassword string
	DemoAdminPassword    string
}

func Load() *Config {
	_ = godotenv.Load()

	originsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	paymentMode := strings.ToLower(getEnv("PAYMENT_MODE", "simulation"))
	if paymentMode != "midtrans" {
		paymentMode = "simulation"
	}

	return &Config{
		AppEnv:               getEnv("APP_ENV", "development"),
		Port:                 getEnv("PORT", "8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://cinetix:cinetix_secret@localhost:5432/cinetix?sslmode=disable"),
		JWTSecret:            getEnv("JWT_SECRET", "dev_jwt_secret_replace_in_production_cinetix"),
		JWTExpiry:            24 * time.Hour,
		CookieSecure:         getBool("COOKIE_SECURE", false),
		CORSAllowedOrigins:   origins,
		TMDBAPIKey:           getEnv("TMDB_API_KEY", ""),
		PaymentMode:          paymentMode,
		MidtransServerKey:    getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:    getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransIsProduction: getBool("MIDTRANS_IS_PRODUCTION", false),
		AutoMigrate:          getBool("AUTO_MIGRATE", true),
		AutoSeed:             getBool("AUTO_SEED", true),
		DemoCustomerPassword: getEnv("DEMO_CUSTOMER_PASSWORD", "DemoCustomer123!"),
		DemoAdminPassword:    getEnv("DEMO_ADMIN_PASSWORD", "DemoAdmin123!"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return b
}
