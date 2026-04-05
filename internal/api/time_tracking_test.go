package api

import "testing"

func TestParseTimeTrackingDuration(t *testing.T) {
	duration, running := parseTimeTrackingDuration(`{"duration":3600,"running":true}`)
	if duration != 3600 {
		t.Fatalf("expected duration 3600, got %d", duration)
	}
	if !running {
		t.Fatal("expected running=true")
	}
}

func TestBuildTimeTrackingValue(t *testing.T) {
	value := buildTimeTrackingValue(5400)
	expected := `{"duration":5400,"running":false}`
	if value != "{\"duration\":5400,\"running\":false}" {
		t.Fatalf("expected %s, got %s", expected, value)
	}
}
