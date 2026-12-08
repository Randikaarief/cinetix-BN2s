package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/middleware"
	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewHandler(db *pgxpool.Pool, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

type UserResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsDemo    bool      `json:"is_demo"`
	CreatedAt time.Time `json:"created_at"`
}

type registerRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type demoRequest struct {
	Role string `json:"role" binding:"required,oneof=customer admin"`
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Data registrasi tidak valid. Pastikan nama, email, dan password (minimal 8 karakter) terisi benar.")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses kata sandi.")
		return
	}

	var u UserResponse
	err = h.db.QueryRow(c.Request.Context(), `
		INSERT INTO users (name, email, password_hash, role, is_demo)
		VALUES ($1, $2, $3, 'customer', FALSE)
		RETURNING id, name, email, role, is_demo, created_at
	`, name, email, string(hash)).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsDemo, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			pkg.RespondError(c, http.StatusConflict, "EMAIL_EXISTS", "Email sudah terdaftar. Silakan gunakan email lain atau masuk.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat akun.")
		return
	}

	token, err := middleware.IssueSessionToken(h.cfg, u.ID, u.Email, u.Role, u.IsDemo)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat sesi.")
		return
	}
	middleware.SetSessionCookie(c, h.cfg, token)
	pkg.RespondCreated(c, gin.H{"user": u})
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Email dan password wajib diisi dengan format yang valid.")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var u UserResponse
	var passwordHash string
	err := h.db.QueryRow(c.Request.Context(), `
		SELECT id, name, email, password_hash, role, is_demo, created_at
		FROM users
		WHERE email = $1
	`, email).Scan(&u.ID, &u.Name, &u.Email, &passwordHash, &u.Role, &u.IsDemo, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau password salah.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memverifikasi login.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		pkg.RespondError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau password salah.")
		return
	}

	token, err := middleware.IssueSessionToken(h.cfg, u.ID, u.Email, u.Role, u.IsDemo)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat sesi.")
		return
	}
	middleware.SetSessionCookie(c, h.cfg, token)
	pkg.RespondOK(c, gin.H{"user": u})
}

func (h *Handler) DemoLogin(c *gin.Context) {
	var req demoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Role demo harus 'customer' atau 'admin'.")
		return
	}

	targetEmail := "demo.customer@cinetix.test"
	if req.Role == "admin" {
		targetEmail = "demo.admin@cinetix.test"
	}

	var u UserResponse
	err := h.db.QueryRow(c.Request.Context(), `
		SELECT id, name, email, role, is_demo, created_at
		FROM users
		WHERE email = $1
	`, targetEmail).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsDemo, &u.CreatedAt)
	if err != nil {
		pkg.RespondError(c, http.StatusNotFound, "DEMO_NOT_FOUND", "Akun demo belum tersedia. Pastikan seed database telah dijalankan.")
		return
	}

	token, err := middleware.IssueSessionToken(h.cfg, u.ID, u.Email, u.Role, u.IsDemo)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat sesi demo.")
		return
	}
	middleware.SetSessionCookie(c, h.cfg, token)
	pkg.RespondOK(c, gin.H{"user": u})
}

func (h *Handler) Logout(c *gin.Context) {
	middleware.ClearSessionCookie(c, h.cfg)
	pkg.RespondOK(c, gin.H{"message": "Berhasil keluar."})
}

func (h *Handler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var u UserResponse
	err := h.db.QueryRow(c.Request.Context(), `
		SELECT id, name, email, role, is_demo, created_at
		FROM users
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsDemo, &u.CreatedAt)
	if err != nil {
		pkg.RespondError(c, http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.")
		return
	}
	pkg.RespondOK(c, gin.H{"user": u})
}
