package utils

import (
	"testing"
	"time"
)

func TestTimeHelpers(t *testing.T) {
	t.Parallel()

	cst := time.FixedZone("CST", 8*3600)
	sample := time.Date(2026, 12, 16, 20, 0, 0, 0, cst)
	wantUTC := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	// NowUTCOr
	if got := NowUTCOr(sample); !got.Equal(wantUTC) || got.Location() != time.UTC {
		t.Fatalf("NowUTCOr(sample) = %v, want %v UTC", got, wantUTC)
	}
	if got := NowUTCOr(time.Time{}); got.IsZero() || got.Location() != time.UTC {
		t.Fatalf("NowUTCOr(zero) = %v, want non-zero UTC", got)
	}

	// NormalizeUTC
	if got := NormalizeUTC(time.Time{}); !got.IsZero() {
		t.Fatalf("NormalizeUTC(zero) = %v, want zero", got)
	}
	if got := NormalizeUTC(sample); !got.Equal(wantUTC) || got.Location() != time.UTC {
		t.Fatalf("NormalizeUTC(sample) = %v, want %v UTC", got, wantUTC)
	}

	// LatestTimeUTC
	earlier := wantUTC.Add(-2 * time.Hour)
	if got := LatestTimeUTC(time.Time{}, earlier, sample, time.Time{}); !got.Equal(wantUTC) || got.Location() != time.UTC {
		t.Fatalf("LatestTimeUTC() = %v, want %v UTC", got, wantUTC)
	}
	if got := LatestTimeUTC(time.Time{}, time.Time{}); !got.IsZero() {
		t.Fatalf("LatestTimeUTC(all zero) = %v, want zero", got)
	}

	// ParseUnixTimestampUTC
	if got := ParseUnixTimestampUTC(0); !got.IsZero() {
		t.Fatalf("ParseUnixTimestampUTC(0) = %v, want zero", got)
	}
	if got := ParseUnixTimestampUTC(-10); !got.IsZero() {
		t.Fatalf("ParseUnixTimestampUTC(-10) = %v, want zero", got)
	}
	if got := ParseUnixTimestampUTC(1765872000); got.Unix() != 1765872000 || got.Location() != time.UTC {
		t.Fatalf("ParseUnixTimestampUTC(seconds) = %v, want unix 1765872000 UTC", got)
	}
	if got := ParseUnixTimestampUTC(1765872000000); got.Unix() != 1765872000 || got.Location() != time.UTC {
		t.Fatalf("ParseUnixTimestampUTC(millis) = %v, want unix 1765872000 UTC", got)
	}
}
