package state

import "testing"

func TestEndTimeRequiresStartTime(t *testing.T) {
	it := Item{ID: 1, Kind: Appointment, Title: "Meeting", Date: "2026-12-01", End: "01:00"}
	if err := it.Validate(); err == nil || err.Error() != "enter a start time or clear the end time" {
		t.Fatalf("appointment with only an end time returned %v", err)
	}
}

func TestOvernightAppointment(t *testing.T) {
	it := Item{ID: 1, Kind: Appointment, Title: "Night shift", Date: "2026-12-31", Start: "22:00", End: "01:00"}
	if err := it.Validate(); err != nil {
		t.Fatalf("overnight appointment rejected: %v", err)
	}
	it.End = it.Start
	if err := it.Validate(); err == nil {
		t.Fatal("appointment with equal start and end times was accepted")
	}
}
