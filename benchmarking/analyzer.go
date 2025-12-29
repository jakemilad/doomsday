package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

type Statistics struct {
	Mean   float64
	Median float64
	StdDev float64
	Min    float64
	Max    float64
	P95    float64
	P99    float64
}

type BenchmarkAnalysis struct {
	TotalRuns         int
	TotalDates        int
	CustomStats       Statistics
	StdlibStats       Statistics
	SpeedupStats      Statistics
	PerDateAnalysis   map[string]*DateAnalysis
	AllResultsMatch   bool
	FailedComparisons int
}

type DateAnalysis struct {
	DateName     string
	CustomStats  Statistics
	StdlibStats  Statistics
	SpeedupStats Statistics
	ResultsMatch bool
}

func AnalyzeBenchmarks(csvFile string) (*BenchmarkAnalysis, error) {
	file, err := os.Open(csvFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	records = records[1:]

	var customNanos, stdlibNanos, speedups []float64
	perDateData := make(map[string]*dateData)
	allMatch := true
	failedCount := 0

	for _, record := range records {
		if len(record) < 13 {
			continue
		}

		dateName := record[1]
		customNano, _ := strconv.ParseFloat(record[5], 64)
		stdlibNano, _ := strconv.ParseFloat(record[6], 64)
		speedup, _ := strconv.ParseFloat(record[9], 64)
		resultsMatch := record[12] == "true"

		customNanos = append(customNanos, customNano)
		stdlibNanos = append(stdlibNanos, stdlibNano)
		speedups = append(speedups, speedup)

		if !resultsMatch {
			allMatch = false
			failedCount++
		}

		if _, exists := perDateData[dateName]; !exists {
			perDateData[dateName] = &dateData{
				customNanos: []float64{},
				stdlibNanos: []float64{},
				speedups:    []float64{},
				allMatch:    true,
			}
		}
		perDateData[dateName].customNanos = append(perDateData[dateName].customNanos, customNano)
		perDateData[dateName].stdlibNanos = append(perDateData[dateName].stdlibNanos, stdlibNano)
		perDateData[dateName].speedups = append(perDateData[dateName].speedups, speedup)
		if !resultsMatch {
			perDateData[dateName].allMatch = false
		}
	}

	analysis := &BenchmarkAnalysis{
		TotalRuns:         len(records),
		TotalDates:        len(perDateData),
		CustomStats:       computeStatistics(customNanos),
		StdlibStats:       computeStatistics(stdlibNanos),
		SpeedupStats:      computeStatistics(speedups),
		PerDateAnalysis:   make(map[string]*DateAnalysis),
		AllResultsMatch:   allMatch,
		FailedComparisons: failedCount,
	}

	for dateName, data := range perDateData {
		analysis.PerDateAnalysis[dateName] = &DateAnalysis{
			DateName:     dateName,
			CustomStats:  computeStatistics(data.customNanos),
			StdlibStats:  computeStatistics(data.stdlibNanos),
			SpeedupStats: computeStatistics(data.speedups),
			ResultsMatch: data.allMatch,
		}
	}

	return analysis, nil
}

type dateData struct {
	customNanos []float64
	stdlibNanos []float64
	speedups    []float64
	allMatch    bool
}

func computeStatistics(data []float64) Statistics {
	if len(data) == 0 {
		return Statistics{}
	}

	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	sum := 0.0
	for _, v := range data {
		sum += v
	}
	mean := sum / float64(len(data))

	median := sorted[len(sorted)/2]
	if len(sorted)%2 == 0 {
		median = (sorted[len(sorted)/2-1] + sorted[len(sorted)/2]) / 2
	}

	variance := 0.0
	for _, v := range data {
		variance += math.Pow(v-mean, 2)
	}
	stdDev := math.Sqrt(variance / float64(len(data)))

	p95Index := int(float64(len(sorted)) * 0.95)
	p99Index := int(float64(len(sorted)) * 0.99)
	if p95Index >= len(sorted) {
		p95Index = len(sorted) - 1
	}
	if p99Index >= len(sorted) {
		p99Index = len(sorted) - 1
	}
	return Statistics{
		Mean:   mean,
		Median: median,
		StdDev: stdDev,
		Min:    sorted[0],
		Max:    sorted[len(sorted)-1],
		P95:    sorted[p95Index],
		P99:    sorted[p99Index],
	}
}
func PrintReport(analysis *BenchmarkAnalysis) {
	fmt.Println("\n╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║         DOOMSDAY ALGORITHM BENCHMARK REPORT                    ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	fmt.Printf("Total Benchmark Runs: %d\n", analysis.TotalRuns)
	fmt.Printf("Test Dates Evaluated: %d\n", analysis.TotalDates)
	fmt.Println()

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("CORRECTNESS VERIFICATION")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	if analysis.AllResultsMatch {
		fmt.Println("✓ All results match stdlib implementation")
	} else {
		fmt.Printf("✗ Failed comparisons: %d/%d\n", analysis.FailedComparisons, analysis.TotalRuns)
	}
	fmt.Println()

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("OVERALL PERFORMANCE (Total Nanoseconds)")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("\nCustom Doomsday Algorithm:")
	printStats(analysis.CustomStats, "ns")
	fmt.Println("\nStdlib time.Weekday():")
	printStats(analysis.StdlibStats, "ns")
	fmt.Println()

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("SPEEDUP ANALYSIS")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("Mean Speedup:     %.2fx faster\n", analysis.SpeedupStats.Mean)
	fmt.Printf("Median Speedup:   %.2fx faster\n", analysis.SpeedupStats.Median)
	fmt.Printf("Min Speedup:      %.2fx faster\n", analysis.SpeedupStats.Min)
	fmt.Printf("Max Speedup:      %.2fx faster\n", analysis.SpeedupStats.Max)
	fmt.Printf("95th Percentile:  %.2fx faster\n", analysis.SpeedupStats.P95)
	fmt.Printf("Std Deviation:    %.2fx\n", analysis.SpeedupStats.StdDev)
	fmt.Println()

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("PER-DATE ANALYSIS")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	var dateNames []string
	for name := range analysis.PerDateAnalysis {
		dateNames = append(dateNames, name)
	}
	sort.Strings(dateNames)

	for _, dateName := range dateNames {
		dateAnalysis := analysis.PerDateAnalysis[dateName]
		fmt.Printf("\n%s:\n", dateName)
		fmt.Printf("  Mean Speedup: %.2fx | Custom: %.0f ns | Stdlib: %.0f ns\n",
			dateAnalysis.SpeedupStats.Mean,
			dateAnalysis.CustomStats.Mean,
			dateAnalysis.StdlibStats.Mean)
	}
	fmt.Println()

	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("SUMMARY")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("The custom Doomsday algorithm is on average %.2fx faster\n", analysis.SpeedupStats.Mean)
	fmt.Printf("than Go's standard library time.Weekday() implementation.\n")
	fmt.Println()
}

func printStats(stats Statistics, unit string) {
	fmt.Printf("  Mean:             %.2f %s\n", stats.Mean, unit)
	fmt.Printf("  Median:           %.2f %s\n", stats.Median, unit)
	fmt.Printf("  Min:              %.2f %s\n", stats.Min, unit)
	fmt.Printf("  Max:              %.2f %s\n", stats.Max, unit)
	fmt.Printf("  Std Deviation:    %.2f %s\n", stats.StdDev, unit)
	fmt.Printf("  95th Percentile:  %.2f %s\n", stats.P95, unit)
	fmt.Printf("  99th Percentile:  %.2f %s\n", stats.P99, unit)
}
