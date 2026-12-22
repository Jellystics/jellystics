package handler

import (
	"testing"
	"time"
)

func TestPreviousMonth(t *testing.T) {
	for now, want := range map[string][2]string{
		"2027-03-31": {"2027-02-01", "2027-02-28"},
		"2026-12-31": {"2026-11-01", "2026-11-30"},
		"2027-03-15": {"2027-02-01", "2027-02-28"},
		"2027-01-01": {"2026-12-01", "2026-12-31"},
		"2028-03-30": {"2028-02-01", "2028-02-29"},
	} {
		at, err := time.Parse("2006-01-02", now)
		if err != nil {
			t.Fatal(err)
		}
		first, last := previousMonth(at)
		if got := [2]string{first.Format("2006-01-02"), last.Format("2006-01-02")}; got != want {
			t.Errorf("previousMonth(%s) = %v, want %v", now, got, want)
		}
	}
}
