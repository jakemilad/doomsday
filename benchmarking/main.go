package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	runBench := flag.Bool("run", false, "Run benchmarks and generate CSV")
	analyze := flag.Bool("analyze", false, "Analyze existing CSV results")
	numRuns := flag.Int("runs", 100, "Number of benchmark runs")
	iterations := flag.Int("iterations", 1000000, "Iterations per run")
	csvFile := flag.String("csv", "results/benchmark_results.csv", "CSV file path")

	flag.Parse()

	if err := os.MkdirAll("results", 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating results directory: %v\n", err)
		os.Exit(1)
	}

	if *runBench {
		config := DefaultConfig()
		config.NumRuns = *numRuns
		config.IterationsPerRun = *iterations
		config.OutputFile = *csvFile

		fmt.Println("═══════════════════════════════════════════════════════════════")
		fmt.Println("RUNNING BENCHMARK SUITE")
		fmt.Println("═══════════════════════════════════════════════════════════════")

		if err := RunBenchmarks(config); err != nil {
			fmt.Fprintf(os.Stderr, "Error running benchmarks: %v\n", err)
			os.Exit(1)
		}

		*analyze = true
	}

	if *analyze {
		fmt.Println("\n═══════════════════════════════════════════════════════════════")
		fmt.Println("ANALYZING RESULTS")
		fmt.Println("═══════════════════════════════════════════════════════════════")

		analysis, err := AnalyzeBenchmarks(*csvFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error analyzing benchmarks: %v\n", err)
			os.Exit(1)
		}

		PrintReport(analysis)
		return
	}

	if !*runBench && !*analyze {
		fmt.Println("Doomsday Algorithm Benchmark Suite")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  Run benchmarks:    go run . -run")
		fmt.Println("  Analyze results:   go run . -analyze")
		fmt.Println("  Both:              go run . -run -analyze")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  go run . -run -runs=50 -iterations=1000000")
		fmt.Println("  go run . -analyze -csv=results/benchmark_results.csv")
		fmt.Println("  go run . -run -runs=100")
	}
}
