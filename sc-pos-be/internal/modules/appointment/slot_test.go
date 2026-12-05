package appointment

import (
	"testing"
	"time"

	"github.com/sc-pos/backend/internal/utils"
)

func TestIsSlotAvailable(t *testing.T) {
	base := time.Date(2026, 12, 10, 10, 0, 0, 0, utils.JakartaLocation)
	booked := []BookedSlot{
		{Start: base, DurationMinutes: 60}, // 10:00 - 11:00
	}

	// Overlapping inside 10:00 - 11:00
	if IsSlotAvailable(booked, base, 60) {
		t.Fatal("expected 10:00 (60m) to be unavailable")
	}
	if IsSlotAvailable(booked, base.Add(-30*time.Minute), 45) {
		t.Fatal("expected 09:30 (45m) overlapping 10:00 to be unavailable")
	}

	// Adjacent slots should be available
	if !IsSlotAvailable(booked, base.Add(-60*time.Minute), 60) {
		t.Fatal("expected 09:00 (60m) ending at 10:00 to be available")
	}
	if !IsSlotAvailable(booked, base.Add(60*time.Minute), 60) {
		t.Fatal("expected 11:00 (60m) starting at 11:00 to be available")
	}
}
