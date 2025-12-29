set -e

echo "════════════════════════════════════════════════════════════════"
echo "Doomsday Algorithm Benchmark Suite"
echo "════════════════════════════════════════════════════════════════"
echo ""

RUNS=100
ITERATIONS=1000000
CSV_FILE="results/benchmark_results.csv"
ANALYZE_ONLY=false
RUN_ONLY=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --runs)
            RUNS="$2"
            shift 2
            ;;
        --iterations)
            ITERATIONS="$2"
            shift 2
            ;;
        --csv)
            CSV_FILE="$2"
            shift 2
            ;;
        --analyze-only)
            ANALYZE_ONLY=true
            shift
            ;;
        --run-only)
            RUN_ONLY=true
            shift
            ;;
        --help)
            echo "Usage: ./run_benchmark.sh [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --runs N             Number of benchmark runs (default: 100)"
            echo "  --iterations N       Iterations per run (default: 1000000)"
            echo "  --csv FILE          CSV output file (default: results/benchmark_results.csv)"
            echo "  --analyze-only      Only analyze existing results"
            echo "  --run-only          Only run benchmarks, skip analysis"
            echo "  --help              Show this help message"
            echo ""
            echo "Examples:"
            echo "  ./run_benchmark.sh"
            echo "  ./run_benchmark.sh --runs 50 --iterations 500000"
            echo "  ./run_benchmark.sh --analyze-only"
            echo "  ./run_benchmark.sh --run-only --runs 200"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

CMD="go run ."

if [ "$ANALYZE_ONLY" = true ]; then
    CMD="$CMD -analyze -csv=$CSV_FILE"
elif [ "$RUN_ONLY" = true ]; then
    CMD="$CMD -run -runs=$RUNS -iterations=$ITERATIONS -csv=$CSV_FILE"
else
    CMD="$CMD -run -runs=$RUNS -iterations=$ITERATIONS -csv=$CSV_FILE"
fi

echo "Running: $CMD"
echo ""
eval $CMD

if [ "$ANALYZE_ONLY" = false ]; then
    METADATA_FILE="${CSV_FILE%.csv}_metadata.txt"
    echo "Saving metadata to: $METADATA_FILE"
    
    cat > "$METADATA_FILE" << EOF
Doomsday Algorithm Benchmark Metadata
======================================

Date: $(date)
Hostname: $(hostname)
Go Version: $(go version)
OS: $(uname -s) $(uname -r)
$(if command -v sw_vers &> /dev/null; then sw_vers; fi)
$(if [ "$(uname)" = "Darwin" ]; then echo "CPU: $(sysctl -n machdep.cpu.brand_string)"; fi)
$(if [ "$(uname)" = "Linux" ]; then echo "CPU: $(lscpu | grep "Model name" | cut -d: -f2 | xargs)"; fi)

Benchmark Configuration
-----------------------
Runs: $RUNS
Iterations per run: $ITERATIONS
CSV Output: $CSV_FILE

Command: $CMD
EOF
    
    echo ""
    echo "Metadata saved to: $METADATA_FILE"
fi

echo ""
echo "════════════════════════════════════════════════════════════════"
echo "Benchmark Complete!"
echo "════════════════════════════════════════════════════════════════"
