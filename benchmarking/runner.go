package main

import (
	"doomsday-algo/doomsday"
	"encoding/csv"
	"fmt"
	"os"
	"time"
)

type BenchmarkResult struct {
	RunNumber    int
	TestDateName string
	Year         int
	Month        int
	Day          int
	CustomNanos  int64
	StdlibNanos  int64
	CustomPerOp  int64
	StdlibPerOp  int64
	Speedup      float64
	CustomResult string
	StdlibResult string
	ResultsMatch bool
}

func RunBenchmarks(config BenchmarkConfig) error {
	fmt.Printf("Starting benchmark suite...\n")
	fmt.Printf("Configuration:\n")
	fmt.Printf("  - Number of runs: %d\n", config.NumRuns)
	fmt.Printf("  - Iterations per run: %d\n", config.IterationsPerRun)
	fmt.Printf("  - Test data: %d\n", len(config.TestDates))
	fmt.Printf("  - Output file: %s\n\n", config.OutputFile)

	file, err := os.Create(config.OutputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"run_number",
		"test_date_name",
		"year",
		"month",
		"day",
		"custom_nanos",
		"stdlib_nanos",
		"custom_ns_per_op",
		"stdlib_ns_per_op",
		"speedup",
		"custom_result",
		"stdlib_result",
		"results_match",
	}

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	totalRuns := config.NumRuns * len(config.TestDates)
	currentRun := 0

	for runNum := 1; runNum <= config.NumRuns; runNum++ {
		for _, testDate := range config.TestDates {
			currentRun++

			result := runSingleBenchmark(
				runNum,
				testDate,
				config.IterationsPerRun,
			)

			// Write result to CSV
			row := []string{
				fmt.Sprintf("%d", result.RunNumber),
				result.TestDateName,
				fmt.Sprintf("%d", result.Year),
				fmt.Sprintf("%d", result.Month),
				fmt.Sprintf("%d", result.Day),
				fmt.Sprintf("%d", result.CustomNanos),
				fmt.Sprintf("%d", result.StdlibNanos),
				fmt.Sprintf("%d", result.CustomPerOp),
				fmt.Sprintf("%d", result.StdlibPerOp),
				fmt.Sprintf("%.4f", result.Speedup),
				result.CustomResult,
				result.StdlibResult,
				fmt.Sprintf("%t", result.ResultsMatch),
			}
			if err := writer.Write(row); err != nil {
				return fmt.Errorf("failed to write CSV row: %w", err)
			}

			// Progress indicator
			if currentRun%10 == 0 || currentRun == totalRuns {
				fmt.Printf("\rProgress: %d/%d runs completed (%.1f%%)",
					currentRun, totalRuns, float64(currentRun)/float64(totalRuns)*100)
			}

			if currentRun%10 == 0 || currentRun == totalRuns {
				fmt.Printf("\rProgress: %d/%d runs completed (%.1f%%)",
					currentRun, totalRuns, float64(currentRun)/float64(totalRuns)*100)
			}
		}
	}
	fmt.Printf("\n\nBenchmark complete. Results saved to: %s\n", config.OutputFile)
	return nil
}

func runSingleBenchmark(runNum int, testDate TestDate, iterations int) BenchmarkResult {
	year, month, day := testDate.Year, testDate.Month, testDate.Day

	start := time.Now()
	var customResult string
	for i := 0; i < iterations; i++ {
		customResult = doomsday.CalculateWeekday(year, month, day)
	}
	customElapsed := time.Since(start)

	start = time.Now()
	var stdlibResult string
	for i := 0; i < iterations; i++ {
		stdlibResult = stdlibWeekday(year, month, day)
	}
	stdlibElapsed := time.Since(start)

	customNanos := customElapsed.Nanoseconds()
	stdlibNanos := stdlibElapsed.Nanoseconds()
	customPerOp := customNanos / int64(iterations)
	stdlibPerOp := stdlibNanos / int64(iterations)
	speedup := float64(stdlibNanos) / float64(customNanos)

	return BenchmarkResult{
		RunNumber:    runNum,
		TestDateName: testDate.Name,
		Year:         year,
		Month:        month,
		Day:          day,
		CustomNanos:  customNanos,
		StdlibNanos:  stdlibNanos,
		CustomPerOp:  customPerOp,
		StdlibPerOp:  stdlibPerOp,
		Speedup:      speedup,
		CustomResult: customResult,
		StdlibResult: stdlibResult,
		ResultsMatch: customResult == stdlibResult,
	}
}

func stdlibWeekday(year, month, day int) string {
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Weekday().String()
}
