package handlers

import (
	"testing"
	"time"
)

func TestPreviousMonth(t *testing.T) {
	tests := []struct {
		name          string
		date          time.Time
		expectedYear  int
		expectedMonth time.Month
	}{
		{"first day of January", time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC), 2026, time.December},
		{"last day of January", time.Date(2027, time.January, 31, 23, 59, 59, 0, time.UTC), 2026, time.December},
		{"day missing from previous month", time.Date(2027, time.March, 31, 12, 0, 0, 0, time.UTC), 2027, time.February},
		{"mid-year", time.Date(2027, time.July, 15, 12, 0, 0, 0, time.UTC), 2027, time.June},
	}

	for _, e := range tests {
		t.Run(e.name, func(t *testing.T) {
			year, month := previousMonth(e.date)
			if year != e.expectedYear || month != e.expectedMonth {
				t.Errorf("expected %d-%02d but got %d-%02d", e.expectedYear, e.expectedMonth, year, month)
			}
		})
	}
}
