package showtimes

import (
	"testing"
	"time"
)

func TestCalculateEndTime(t *testing.T) {
	start := time.Date(2026, 12, 8, 14, 0, 0, 0, time.UTC)
	end := CalculateEndTime(start, 120)
	want := time.Date(2026, 12, 8, 16, 15, 0, 0, time.UTC)
	if !end.Equal(want) {
		t.Fatalf("CalculateEndTime() = %v, want %v", end, want)
	}
}

func TestIntervalsOverlap(t *testing.T) {
	base := time.Date(2026, 12, 8, 14, 0, 0, 0, time.UTC)
	end1 := CalculateEndTime(base, 120) // 16:15

	// Exact boundary: second showtime starts exactly at 16:15 -> must NOT overlap
	nextExact := end1
	nextExactEnd := CalculateEndTime(nextExact, 100)
	if IntervalsOverlap(base, end1, nextExact, nextExactEnd) {
		t.Errorf("expected sequential boundary [14:00,16:15) and [16:15,18:10) not to overlap")
	}

	// Overlapping by 1 minute: starts at 16:14 -> MUST overlap
	overlapStart := end1.Add(-1 * time.Minute)
	overlapEnd := CalculateEndTime(overlapStart, 100)
	if !IntervalsOverlap(base, end1, overlapStart, overlapEnd) {
		t.Errorf("expected [14:00,16:15) and [16:14,18:09) to overlap")
	}

	// Enclosing interval
	earlyStart := base.Add(-30 * time.Minute)
	lateEnd := end1.Add(30 * time.Minute)
	if !IntervalsOverlap(base, end1, earlyStart, lateEnd) {
		t.Errorf("expected enclosing interval to overlap")
	}
}
