package model

import (
	"testing"
	"time"
)

func TestNewTimeEntryBuildsDurationAndDate(t *testing.T) {
	now := time.Date(2026, time.April, 3, 10, 0, 0, 0, time.UTC)

	entry, err := NewTimeEntry("item-1", 2, "09:15", "11:45", now)
	if err != nil {
		t.Fatalf("expected valid time entry, got error: %v", err)
	}

	if entry.EntryDate != "2026-04-02" {
		t.Fatalf("expected entry date 2026-04-02, got %s", entry.EntryDate)
	}

	if entry.DurationMinutes != 150 {
		t.Fatalf("expected 150 minutes, got %d", entry.DurationMinutes)
	}

	if entry.DurationText() != "02h30" {
		t.Fatalf("expected formatted duration 02h30, got %s", entry.DurationText())
	}
}

func TestNewTimeEntryRejectsInvalidRange(t *testing.T) {
	now := time.Date(2026, time.April, 3, 10, 0, 0, 0, time.UTC)

	_, err := NewTimeEntry("item-1", 3, "14:00", "09:00", now)
	if err == nil {
		t.Fatal("expected invalid time range to return an error")
	}
}
