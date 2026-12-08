package pkg

import (
	"testing"
	"time"
)

func TestRowLabel(t *testing.T) {
	cases := []struct {
		idx  int
		want string
	}{
		{0, "A"},
		{1, "B"},
		{25, "Z"},
		{26, "AA"},
		{27, "AB"},
	}
	for _, tc := range cases {
		if got := RowLabel(tc.idx); got != tc.want {
			t.Errorf("RowLabel(%d) = %q, want %q", tc.idx, got, tc.want)
		}
	}
}

func TestGenerateQRToken(t *testing.T) {
	t1, err := GenerateQRToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t2, err := GenerateQRToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(t1) != 64 {
		t.Errorf("expected 64 hex chars (32 bytes), got %d", len(t1))
	}
	if t1 == t2 {
		t.Errorf("expected distinct CSPRNG tokens")
	}
}

func TestGenerateBookingCode(t *testing.T) {
	ref := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	code, err := GenerateBookingCode(ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != len("CTX-20261208-XXXXXX") {
		t.Errorf("unexpected booking code format: %s", code)
	}
}

func TestComputeMidtransSignature(t *testing.T) {
	sig := ComputeMidtransSignature("CTX-20261208-ABC123", "200", "100000.00", "SB-Mid-server-test")
	if len(sig) != 128 {
		t.Errorf("expected 128-char SHA512 hex digest, got %d", len(sig))
	}
}
