package state

import "testing"

func TestEndTimeRequiresStartTime(t *testing.T) {
	it := Item{ID: 1, Kind: Appointment, Title: "Meeting", Date: "2026-12-01", End: "01:00"}
	if err := it.Validate(); err == nil || err.Error() != "enter a start time or clear the end time" {
		t.Fatalf("appointment with only an end time returned %v", err)
	}
}
