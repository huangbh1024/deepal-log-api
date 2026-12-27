package format

import (
	"testing"
	"time"
)

func TestYuanAndUnitPrice(t *testing.T) {
	if got := Yuan(6840); got != "¥68.40" {
		t.Fatalf("Yuan(6840) = %q", got)
	}
	if got := Yuan(5); got != "¥0.05" {
		t.Fatalf("Yuan(5) = %q", got)
	}
	if got := UnitPrice(126); got != "¥1.26/度" {
		t.Fatalf("UnitPrice(126) = %q", got)
	}
}

func TestKwh(t *testing.T) {
	if got := Kwh(54.2); got != "54.2 kWh" {
		t.Fatalf("Kwh(54.2) = %q", got)
	}
	if got := Kwh(38); got != "38.0 kWh" {
		t.Fatalf("Kwh(38) = %q", got)
	}
}

func TestOccurredLabel(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 12, 27, 20, 0, 0, 0, loc)
	cases := []struct {
		name string
		at   time.Time
		want string
	}{
		{"today", time.Date(2026, 12, 27, 17, 30, 0, 0, loc), "今天 17:30"},
		{"yesterday", time.Date(2026, 12, 26, 8, 42, 0, 0, loc), "昨天 08:42"},
		{"same year", time.Date(2026, 6, 12, 10, 0, 0, 0, loc), "6月12日 10:00"},
		{"previous year", time.Date(2025, 12, 31, 23, 5, 0, 0, loc), "2025年12月31日 23:05"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := OccurredLabel(tc.at, now); got != tc.want {
				t.Fatalf("OccurredLabel() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMonthDayAndClock(t *testing.T) {
	at := time.Date(2026, 6, 27, 17, 30, 0, 0, time.Local)
	if got := MonthDay(at); got != "6月27日" {
		t.Fatalf("MonthDay() = %q", got)
	}
	if got := Clock(at); got != "17:30" {
		t.Fatalf("Clock() = %q", got)
	}
}
