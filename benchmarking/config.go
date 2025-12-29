package main

type BenchmarkConfig struct {
	NumRuns          int
	IterationsPerRun int
	OutputFile       string
	TestDates        []TestDate
}

type TestDate struct {
	Year  int
	Month int
	Day   int
	Name  string
}

func DefaultConfig() BenchmarkConfig {
	return BenchmarkConfig{
		NumRuns:          100,
		IterationsPerRun: 1_000_000,
		OutputFile:       "results/benchmark_results.csv",
		TestDates: []TestDate{
			{2024, 2, 29, "Leap Year Date"},
			{2000, 1, 1, "Y2K"},
			{1999, 12, 31, "Pre-Y2K"},
			{1946, 4, 17, "Syrian Independence Day"},
			{1789, 7, 14, "Bastille Day"},
			{1848, 2, 21, "Communist Manifesto Publication"},
			{2025, 12, 25, "Christmas 2025"},
			{1969, 7, 20, "Moon Landing"},
			{2099, 12, 31, "End of Supported Range"},
		},
	}
}
