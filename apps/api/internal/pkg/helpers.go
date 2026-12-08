package pkg

import (
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

var WIBLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}()

// GenerateQRToken generates 32 cryptographically random bytes encoded as 64-char hex.
func GenerateQRToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GenerateBookingCode generates a readable unique booking code like CTX-20261208-A1B2C3.
func GenerateBookingCode(now time.Time) (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	wib := now.In(WIBLocation)
	return fmt.Sprintf("CTX-%s-%s", wib.Format("20060102"), strings.ToUpper(hex.EncodeToString(b))), nil
}

// ComputeMidtransSignature calculates SHA512(order_id + status_code + gross_amount + server_key).
func ComputeMidtransSignature(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

// RowLabel converts a 0-based row index to A, B, ..., Z, AA, AB...
func RowLabel(index int) string {
	if index < 0 {
		return "A"
	}
	result := ""
	n := index
	for {
		result = string(rune('A'+(n%26))) + result
		n = n/26 - 1
		if n < 0 {
			break
		}
	}
	return result
}
