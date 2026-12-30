package handlers

import (
	"slices"
	"testing"
	"time"

	"github.com/cxt314/drvc-go/internal/models"
)

func TestConvertMileageLogToCSVRaw_TripCost(t *testing.T) {
	vehicle := models.Vehicle{Name: "Car", BillingType: "Basic", BasePerMile: models.ToUSD(0.50)}
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	riders := []models.Member{{Name: "Alice"}, {Name: "Bob"}}

	// trips are newest first, as returned by the database
	log := models.MileageLog{
		Vehicle: vehicle,
		Year:    2024,
		Month:   1,
		Trips: []models.Trip{
			{MileageLog: models.MileageLog{Vehicle: vehicle}, TripDate: date, StartMileage: 1025, EndMileage: 1225,
				LongDistanceDays: 1, Destination: "City", Purpose: "Visit", Riders: riders[:1]},
			{MileageLog: models.MileageLog{Vehicle: vehicle}, TripDate: date, StartMileage: 1000, EndMileage: 1025,
				Destination: "Town", Purpose: "Shopping", Riders: riders},
		},
	}

	rows := convertMileageLogToCSVRaw(log)

	want := [][]string{
		{"Date", "End mileage 3-digits", "Miles", "Destination", "Purpose", "Cost", "Riders"},
		{"2024-01-02", "25", "25", "Town", "Shopping", "12.50", "Alice", "Bob"},
		{"2024-01-02", "225", "200", "City", "Visit", "85.00", "Alice"},
	}
	got := rows[len(rows)-len(want):]

	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Errorf("row %d: got %q, want %q", i, got[i], want[i])
		}
	}
}
