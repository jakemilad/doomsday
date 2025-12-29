package main

import (
	"doomsday-algo/doomsday"
	"fmt"
	"time"
)

func stdlibWeekday(year, month, day int) string {
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Weekday().String()
}

func benchmark() {
	year := 2001
	month := 2
	day := 13

	const iterations = 1_000_000

	start := time.Now()
	for i := 0; i < iterations; i++ {
		_ = doomsday.CalculateWeekday(year, month, day)
	}
	elapsedCustom := time.Since(start)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		_ = stdlibWeekday(year, month, day)
	}
	elapsedStd := time.Since(start)

	fmt.Printf("Custom doomsday: %s (%d ns/op)\n", elapsedCustom, elapsedCustom.Nanoseconds()/iterations)
	fmt.Printf("time.Weekday():  %s (%d ns/op)\n", elapsedStd, elapsedStd.Nanoseconds()/iterations)

	speedup := float64(elapsedStd) / float64(elapsedCustom)
	fmt.Printf("\nSpeedup: %.2fx faster than stdlib\n", speedup)

	fmt.Printf(
		"\nResult check: custom=%s stdlib=%s\n",
		doomsday.CalculateWeekday(year, month, day),
		stdlibWeekday(year, month, day),
	)
}
