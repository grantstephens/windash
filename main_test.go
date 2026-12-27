package main

import (
	"math"
	"testing"
	"time"
)

func date(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC)
}

func TestSamePeriodLastYear(t *testing.T) {
	for _, tc := range []struct {
		now, start, end time.Time
	}{
		{date(2026, time.December, 25, 6), date(2025, time.December, 1, 0), date(2025, time.December, 26, 0)},
		{date(2027, time.January, 1, 0), date(2026, time.January, 1, 0), date(2026, time.January, 2, 0)},
		// 29 February has no counterpart and must not spill into March.
		{date(2028, time.February, 29, 12), date(2027, time.February, 1, 0), date(2027, time.March, 1, 0)},
	} {
		start, end := samePeriodLastYear(tc.now)
		if want := tc.end.Add(-time.Second); !start.Equal(tc.start) || !end.Equal(want) {
			t.Errorf("samePeriodLastYear(%v) = %v, %v; want %v, %v", tc.now, start, end, tc.start, want)
		}
	}
}

func TestCapacityFactor(t *testing.T) {
	start, end := date(2026, time.December, 1, 0), date(2027, time.January, 1, 0)

	// 10 days at 1 MW average is 40% of 2.5 MW, however long the month is.
	if got := capacityFactor(240, start, end, date(2026, time.December, 11, 0)); math.Abs(got-40) > 1e-9 {
		t.Errorf("period in progress: got %v, want 40", got)
	}
	if got := capacityFactor(744, start, end, date(2027, time.March, 1, 0)); math.Abs(got-40) > 1e-9 {
		t.Errorf("completed period: got %v, want 40", got)
	}
	if got := capacityFactor(0, start, end, start); got != 0 {
		t.Errorf("period just started: got %v, want 0", got)
	}
}

func TestResponseParsing(t *testing.T) {
	got, err := energyYieldMWh([]byte(`{"data":[{"energyYield":1500},{"energyYield":2500}]}`))
	if err != nil || got != 4 {
		t.Errorf("energyYieldMWh = %v, %v; want 4, nil", got, err)
	}
	if _, err := energyYieldMWh([]byte("<html>upstream error</html>")); err == nil {
		t.Error("energyYieldMWh accepted an HTML error page")
	}
	for _, body := range []string{`{"data":[]}`, `{"error":"nope"}`, "<html></html>"} {
		if hasData([]byte(body)) {
			t.Errorf("hasData(%q) = true, want false", body)
		}
	}
}
