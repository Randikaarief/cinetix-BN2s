package bookings

import (
	"reflect"
	"testing"
)

func TestDeduplicateAndSortSeatIDs(t *testing.T) {
	input := []int64{45, 12, 45, 99, 12, -1, 0, 7}
	want := []int64{7, 12, 45, 99}
	got := DeduplicateAndSortSeatIDs(input)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DeduplicateAndSortSeatIDs() = %v, want %v", got, want)
	}
}
