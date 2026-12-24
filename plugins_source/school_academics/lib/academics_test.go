package lib

import (
	"testing"
	"time"
)

func TestBatchDisplayName(t *testing.T) {
	b := Batch{Name: "Class X - A", Code: "10A-2026"}
	if got := b.DisplayName(); got != "Class X - A (10A-2026)" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatSemesterCodePrefix(t *testing.T) {
	d := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	if got := formatSemesterCodePrefix(d); got != "APRI2026" {
		t.Fatalf("got %q, want APRI2026", got)
	}
	d2 := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	if got := formatSemesterCodePrefix(d2); got != "MAY2026" {
		t.Fatalf("got %q, want MAY2026", got)
	}
}

func TestParsePeriodsPerDay(t *testing.T) {
	cases := []struct {
		raw  string
		want int
		ok   bool
	}{
		{"", DefaultPeriodsPerDay, true},
		{"  ", DefaultPeriodsPerDay, true},
		{"1", 1, true},
		{"7", 7, true},
		{"12", 12, true},
		{"0", 0, false},
		{"-3", 0, false},
		{"13", 0, false},
		{"abc", 0, false},
	}
	for _, tc := range cases {
		got, err := parsePeriodsPerDay(tc.raw)
		if tc.ok && err != nil {
			t.Errorf("parsePeriodsPerDay(%q) unexpected error: %v", tc.raw, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("parsePeriodsPerDay(%q) expected error, got %d", tc.raw, got)
		}
		if tc.ok && got != tc.want {
			t.Errorf("parsePeriodsPerDay(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}
