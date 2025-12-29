package main

import (
	"doomsday-algo/doomsday"
	"testing"
	"time"
)

func BenchmarkCustomDoomsday(b *testing.B) {
	year := 2024
	month := 2
	day := 29

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = doomsday.CalculateWeekday(year, month, day)
	}
}

func BenchmarkStdlibWeekday(b *testing.B) {
	year := 2024
	month := 2
	day := 29

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		_ = t.Weekday().String()
	}
}

func TestCalculateWeekday(t *testing.T) {
	testCases := []struct {
		year  int
		month int
		day   int
		want  string
	}{
		{2024, 2, 29, "Thursday"},
		{2000, 1, 1, "Saturday"},
		{1999, 12, 31, "Friday"},
		{2023, 7, 4, "Tuesday"},
		{1776, 7, 4, "Thursday"},
		{2025, 12, 25, "Thursday"},
	}

	for _, tc := range testCases {
		got := doomsday.CalculateWeekday(tc.year, tc.month, tc.day)

		date := time.Date(tc.year, time.Month(tc.month), tc.day, 0, 0, 0, 0, time.UTC)
		stdlibResult := date.Weekday().String()

		if got != stdlibResult {
			t.Errorf("CalculateWeekday(%d, %d, %d) = %s; stdlib says %s",
				tc.year, tc.month, tc.day, got, stdlibResult)
		}

		if tc.want != "" && got != tc.want {
			t.Errorf("CalculateWeekday(%d, %d, %d) = %s; want %s",
				tc.year, tc.month, tc.day, got, tc.want)
		}
	}
}
