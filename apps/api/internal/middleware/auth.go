package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	SessionCookieName = "cinetix_token"
	CtxUserIDKey      = "auth_user_id"
	CtxUserRoleKey    = "auth_user_role"
	CtxUserEmailKey   = "auth_user_email"
	CtxUserIsDemoKey  = "auth_user_is_demo"
)

type Claims struct {
	UserID int64  `json:"uid"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	IsDemo bool   `json:"is_demo"`
	jwt.RegisteredClaims
}

func IssueSessionToken(cfg *config.Config, userID int64, email, role string, isDemo bool) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		IsDemo: isDemo,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.JWTExpiry)),
			Issuer:    "cinetix-api",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

func SetSessionCookie(c *gin.Context, cfg *config.Config, token string) {
	sameSite := http.SameSiteLaxMode
	if cfg.CookieSecure {
		sameSite = http.SameSiteNoneMode
	}
	c.SetSameSite(sameSite)
	c.SetCookie(
		SessionCookieName,
		token,
		int(cfg.JWTExpiry.Seconds()),
		"/",
		"",
		cfg.CookieSecure,
		true, // httpOnly
	)
}

func ClearSessionCookie(c *gin.Context, cfg *config.Config) {
	sameSite := http.SameSiteLaxMode
	if cfg.CookieSecure {
		sameSite = http.SameSiteNoneMode
	}
	c.SetSameSite(sameSite)
	c.SetCookie(SessionCookieName, "", -1, "/", "", cfg.CookieSecure, true)
}

func RequireAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, err := c.Cookie(SessionCookieName)
		if err != nil || rawToken == "" {
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				rawToken = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if rawToken == "" {
			pkg.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk terlebih dahulu.")
			return
		}

		parsed, err := jwt.ParseWithClaims(rawToken, &Claims{}, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !parsed.Valid {
			pkg.RespondError(c, http.StatusUnauthorized, "INVALID_SESSION", "Sesi Anda telah berakhir atau tidak valid.")
			return
		}

		claims, ok := parsed.Claims.(*Claims)
		if !ok {
			pkg.RespondError(c, http.StatusUnauthorized, "INVALID_SESSION", "Sesi tidak valid.")
			return
		}

		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxUserRoleKey, claims.Role)
		c.Set(CtxUserEmailKey, claims.Email)
		c.Set(CtxUserIsDemoKey, claims.IsDemo)
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, _ := c.Get(CtxUserRoleKey)
		if userRole != role {
			pkg.RespondError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengakses resource ini.")
			return
		}
		c.Next()
	}
}

func GetUserID(c *gin.Context) int64 {
	v, _ := c.Get(CtxUserIDKey)
	id, _ := v.(int64)
	return id
}

func GetUserRole(c *gin.Context) string {
	v, _ := c.Get(CtxUserRoleKey)
	s, _ := v.(string)
	return s
}

func GetIsDemo(c *gin.Context) bool {
	v, _ := c.Get(CtxUserIsDemoKey)
	b, _ := v.(bool)
	return b
}
