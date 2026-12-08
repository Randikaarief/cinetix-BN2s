package payments

import (
	"bytes"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/middleware"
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

type payReq struct {
	Mode string `json:"mode"` // optional override "simulation" when PAYMENT_MODE=simulation
}

func (h *Handler) PayBooking(c *gin.Context) {
	bookingID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || bookingID <= 0 {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "ID booking tidak valid.")
		return
	}

	var req payReq
	_ = c.ShouldBindJSON(&req)

	userID := middleware.GetUserID(c)
	ctx := c.Request.Context()

	useMidtrans := h.cfg.PaymentMode == "midtrans" && h.cfg.MidtransServerKey != "" && req.Mode != "simulation"

	if !useMidtrans {
		h.handleSimulationPayment(c, userID, bookingID)
		return
	}

	// Midtrans Snap token generation
	var bookingCode, userName, userEmail string
	var totalPrice int64
	var ownerID int64
	var status string
	var expiresAt time.Time

	err = h.db.QueryRow(ctx, `
		SELECT b.booking_code, b.total_price, b.user_id, b.status, b.expires_at, u.name, u.email
		FROM bookings b
		JOIN users u ON u.id = b.user_id
		WHERE b.id = $1
	`, bookingID).Scan(&bookingCode, &totalPrice, &ownerID, &status, &expiresAt, &userName, &userEmail)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "BOOKING_NOT_FOUND", "Booking tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa booking.")
		return
	}

	if ownerID != userID {
		pkg.RespondError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke booking ini.")
		return
	}
	if status == "paid" {
		pkg.RespondError(c, http.StatusConflict, "ALREADY_PAID", "Booking ini sudah dibayar.")
		return
	}
	if status == "expired" || !expiresAt.After(time.Now().UTC()) {
		pkg.RespondError(c, http.StatusConflict, "BOOKING_EXPIRED", "Waktu pembayaran telah habis.")
		return
	}

	remainingMins := int(time.Until(expiresAt).Minutes())
	if remainingMins < 1 {
		remainingMins = 1
	}

	snapEndpoint := "https://app.sandbox.midtrans.com/snap/v1/transactions"
	if h.cfg.MidtransIsProduction {
		snapEndpoint = "https://app.midtrans.com/snap/v1/transactions"
	}

	payload := map[string]any{
		"transaction_details": map[string]any{
			"order_id":     bookingCode,
			"gross_amount": totalPrice,
		},
		"customer_details": map[string]any{
			"first_name": userName,
			"email":      userEmail,
		},
		"custom_expiry": map[string]any{
			"order_time":      time.Now().In(pkg.WIBLocation).Format("2006-01-02 15:04:05 -0700"),
			"expiry_duration": remainingMins,
			"unit":            "minute",
		},
	}

	bodyBytes, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, snapEndpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyiapkan permintaan Midtrans.")
		return
	}
	authHeader := base64.StdEncoding.EncodeToString([]byte(h.cfg.MidtransServerKey + ":"))
	httpReq.Header.Set("Authorization", "Basic "+authHeader)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		pkg.RespondError(c, http.StatusBadGateway, "MIDTRANS_ERROR", "Gagal menghubungi gateway Midtrans.")
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		pkg.RespondError(c, http.StatusBadGateway, "MIDTRANS_ERROR", "Midtrans menolak pembuatan transaksi: "+string(respBody))
		return
	}

	var snapResp struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(respBody, &snapResp); err != nil || snapResp.Token == "" {
		pkg.RespondError(c, http.StatusBadGateway, "MIDTRANS_ERROR", "Respons Midtrans tidak valid.")
		return
	}

	_, _ = h.db.Exec(ctx, `
		INSERT INTO payments (booking_id, provider, order_id, gross_amount, status, raw_payload)
		VALUES ($1, 'midtrans', $2, $3, 'snap_created', $4::jsonb)
	`, bookingID, bookingCode, totalPrice, string(respBody))

	pkg.RespondOK(c, gin.H{
		"mode":         "midtrans",
		"snap_token":   snapResp.Token,
		"redirect_url": snapResp.RedirectURL,
		"client_key":   h.cfg.MidtransClientKey,
	})
}

func (h *Handler) handleSimulationPayment(c *gin.Context, userID, bookingID int64) {
	ctx := c.Request.Context()
	qrToken, err := pkg.GenerateQRToken()
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menerbitkan token e-ticket.")
		return
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi pembayaran.")
		return
	}
	defer tx.Rollback(ctx)

	var bookingCode string
	var totalPrice int64
	var paidAt time.Time
	paymentRef := fmt.Sprintf("SIM-%d-%d", bookingID, time.Now().Unix())

	// Atomic race-safe update: only succeeds if status = 'pending' AND expires_at > now()
	err = tx.QueryRow(ctx, `
		UPDATE bookings
		SET status = 'paid', paid_at = now(), qr_token = $2, payment_ref = $3
		WHERE id = $1 AND user_id = $4 AND status = 'pending' AND expires_at > now()
		RETURNING booking_code, total_price, paid_at
	`, bookingID, qrToken, paymentRef, userID).Scan(&bookingCode, &totalPrice, &paidAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var ownerID int64
			var curStatus string
			var exp time.Time
			lookupErr := tx.QueryRow(ctx, `SELECT user_id, status, expires_at FROM bookings WHERE id = $1`, bookingID).
				Scan(&ownerID, &curStatus, &exp)
			if lookupErr != nil {
				pkg.RespondError(c, http.StatusNotFound, "BOOKING_NOT_FOUND", "Booking tidak ditemukan.")
				return
			}
			if ownerID != userID {
				pkg.RespondError(c, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke booking ini.")
				return
			}
			if curStatus == "paid" {
				pkg.RespondError(c, http.StatusConflict, "ALREADY_PAID", "Booking ini sudah dibayar.")
				return
			}
			// Mark expired if overdue
			_, _ = tx.Exec(ctx, `UPDATE bookings SET status = 'expired' WHERE id = $1 AND status = 'pending'`, bookingID)
			_, _ = tx.Exec(ctx, `DELETE FROM booking_seats WHERE booking_id = $1`, bookingID)
			_ = tx.Commit(ctx)
			pkg.RespondError(c, http.StatusConflict, "BOOKING_EXPIRED", "Waktu pembayaran telah kedaluwarsa. Silakan pilih kursi kembali.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses pembayaran.")
		return
	}

	rawPayload, _ := json.Marshal(map[string]any{
		"provider":    "simulation",
		"payment_ref": paymentRef,
		"paid_at":     paidAt,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO payments (booking_id, provider, order_id, gross_amount, status, raw_payload)
		VALUES ($1, 'simulation', $2, $3, 'settlement', $4::jsonb)
	`, bookingID, bookingCode, totalPrice, string(rawPayload)); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mencatat audit pembayaran.")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyelesaikan pembayaran.")
		return
	}

	middleware.LogEvent("booking_paid", map[string]any{
		"booking_id":   bookingID,
		"booking_code": bookingCode,
		"user_id":      userID,
		"total_price":  totalPrice,
		"provider":     "simulation",
	})

	pkg.RespondOK(c, gin.H{
		"mode":         "simulation",
		"status":       "paid",
		"booking_id":   bookingID,
		"booking_code": bookingCode,
		"qr_token":     qrToken,
		"paid_at":      paidAt,
	})
}

type midtransWebhookPayload struct {
	OrderID           string `json:"order_id" binding:"required"`
	StatusCode        string `json:"status_code" binding:"required"`
	GrossAmount       string `json:"gross_amount" binding:"required"`
	SignatureKey      string `json:"signature_key" binding:"required"`
	TransactionStatus string `json:"transaction_status" binding:"required"`
	FraudStatus       string `json:"fraud_status"`
	TransactionID     string `json:"transaction_id"`
}

func (h *Handler) MidtransWebhook(c *gin.Context) {
	if h.cfg.MidtransServerKey == "" {
		pkg.RespondError(c, http.StatusServiceUnavailable, "MIDTRANS_NOT_CONFIGURED", "MIDTRANS_SERVER_KEY belum dikonfigurasi.")
		return
	}

	rawBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Body webhook tidak dapat dibaca.")
		return
	}

	var payload midtransWebhookPayload
	if err := json.Unmarshal(rawBytes, &payload); err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Payload webhook Midtrans tidak valid.")
		return
	}

	expectedSig := pkg.ComputeMidtransSignature(payload.OrderID, payload.StatusCode, payload.GrossAmount, h.cfg.MidtransServerKey)
	if !hmac.Equal([]byte(strings.ToLower(expectedSig)), []byte(strings.ToLower(payload.SignatureKey))) {
		pkg.RespondError(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "Signature webhook Midtrans tidak valid.")
		return
	}

	grossFloat, err := strconv.ParseFloat(payload.GrossAmount, 64)
	if err != nil {
		pkg.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Format gross_amount tidak valid.")
		return
	}
	grossAmount := int64(grossFloat)

	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi webhook.")
		return
	}
	defer tx.Rollback(ctx)

	var bookingID, expectedTotal int64
	var currentStatus string
	err = tx.QueryRow(ctx, `
		SELECT id, total_price, status
		FROM bookings
		WHERE booking_code = $1
		FOR UPDATE
	`, payload.OrderID).Scan(&bookingID, &expectedTotal, &currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			pkg.RespondError(c, http.StatusNotFound, "ORDER_NOT_FOUND", "Order tidak ditemukan.")
			return
		}
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa order.")
		return
	}

	if grossAmount != expectedTotal {
		pkg.RespondError(c, http.StatusUnprocessableEntity, "AMOUNT_MISMATCH", "Nominal pembayaran tidak cocok dengan total booking.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO payments (booking_id, provider, order_id, gross_amount, status, raw_payload)
		VALUES ($1, 'midtrans', $2, $3, $4, $5::jsonb)
	`, bookingID, payload.OrderID, grossAmount, payload.TransactionStatus, string(rawBytes))

	// Idempotent handling: if already paid, return 200 OK without duplicating ticket
	if currentStatus == "paid" {
		_ = tx.Commit(ctx)
		pkg.RespondOK(c, gin.H{"received": true, "idempotent": true})
		return
	}

	isSettled := payload.TransactionStatus == "settlement" ||
		(payload.TransactionStatus == "capture" && (payload.FraudStatus == "" || payload.FraudStatus == "accept"))

	if isSettled {
		qrToken, err := pkg.GenerateQRToken()
		if err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat QR token.")
			return
		}
		_, err = tx.Exec(ctx, `
			UPDATE bookings
			SET status = 'paid', paid_at = now(), qr_token = $2, payment_ref = $3
			WHERE id = $1 AND status = 'pending'
		`, bookingID, qrToken, payload.TransactionID)
		if err != nil {
			pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui status pembayaran.")
			return
		}
		middleware.LogEvent("booking_paid", map[string]any{
			"booking_id":   bookingID,
			"booking_code": payload.OrderID,
			"total_price":  grossAmount,
			"provider":     "midtrans",
		})
	} else if payload.TransactionStatus == "expire" || payload.TransactionStatus == "cancel" || payload.TransactionStatus == "deny" {
		if currentStatus == "pending" {
			_, _ = tx.Exec(ctx, `UPDATE bookings SET status = 'expired' WHERE id = $1`, bookingID)
			_, _ = tx.Exec(ctx, `DELETE FROM booking_seats WHERE booking_id = $1`, bookingID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		pkg.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan hasil webhook.")
		return
	}

	pkg.RespondOK(c, gin.H{"received": true})
}
