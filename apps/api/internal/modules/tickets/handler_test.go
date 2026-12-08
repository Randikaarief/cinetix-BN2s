package tickets

import (
	"testing"
	"time"
)

func TestIsWithinCheckInWindow(t *testing.T) {
	start := time.Date(2026, 12, 8, 19, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 8, 21, 15, 0, 0, time.UTC)

	if IsWithinCheckInWindow(start.Add(-2*time.Hour-1*time.Minute), start, end) {
		t.Errorf("expected 2h01m before start to be rejected")
	}
	if !IsWithinCheckInWindow(start.Add(-2*time.Hour), start, end) {
		t.Errorf("expected exactly 2h before start to be accepted")
	}
	if !IsWithinCheckInWindow(start.Add(30*time.Minute), start, end) {
		t.Errorf("expected mid-showtime to be accepted")
	}
	if !IsWithinCheckInWindow(end, start, end) {
		t.Errorf("expected exact end_time to be accepted")
	}
	if IsWithinCheckInWindow(end.Add(1*time.Minute), start, end) {
		t.Errorf("expected after end_time to be rejected")
	}
}
