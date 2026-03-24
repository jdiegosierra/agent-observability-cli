package validate

import (
	"testing"
	"time"
)

func TestParseTimeRangeWithSince(t *testing.T) {
	rangeWindow, err := ParseTimeRange("15m", "", "", time.Hour)
	if err != nil {
		t.Fatalf("parse time range: %v", err)
	}

	delta := rangeWindow.To.Sub(rangeWindow.From)
	if delta < 14*time.Minute || delta > 16*time.Minute {
		t.Fatalf("range delta = %s, want about 15m", delta)
	}
}

func TestParseTimeRangeRejectsMixedFlags(t *testing.T) {
	if _, err := ParseTimeRange("15m", "2026-03-24T10:00:00Z", "", time.Hour); err == nil {
		t.Fatal("expected error when mixing --since with --from")
	}
}

func TestParseTimeValueUnixSeconds(t *testing.T) {
	parsed, err := ParseTimeValue("1710000000")
	if err != nil {
		t.Fatalf("parse time value: %v", err)
	}

	if parsed.UTC().Unix() != 1710000000 {
		t.Fatalf("unix = %d, want 1710000000", parsed.UTC().Unix())
	}
}
