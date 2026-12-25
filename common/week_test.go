package common

import (
	"testing"
	"time"
)

func TestISOWeeksAndShanghaiBoundary(t *testing.T) {
	cases := []struct {
		at, start, end string
		y, w           int
	}{
		{"2021-01-01T00:00:00+08:00", "2020-12-28", "2021-01-03", 2020, 53},
		{"2024-12-30T00:00:00+08:00", "2024-12-30", "2025-01-05", 2025, 1},
		{"2026-12-27T15:59:59Z", "2026-12-21", "2026-12-27", 2026, 52},
		{"2026-12-27T16:00:00Z", "2026-12-28", "2027-01-03", 2026, 53},
	}
	for _, c := range cases {
		t.Run(c.at, func(t *testing.T) {
			at, _ := time.Parse(time.RFC3339, c.at)
			w := WeekOf(at)
			if w.Start != c.start || w.End != c.end || w.Year != c.y || w.Number != c.w {
				t.Fatalf("unexpected week: %+v", w)
			}
		})
	}
	if _, err := ParseWeek("2026-12-22"); err == nil {
		t.Fatal("accepted a non-Monday")
	}
}
