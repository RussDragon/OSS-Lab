# OSS LLM Lab - Makefile
#
# Simple targets for semgrep scanning of OWASP Benchmark and FP dataset generation

# Variables
BENCHMARK_DIR := data/repos/BenchmarkJava/src/main/java/org/owasp/benchmark/testcode
SCAN_RESULTS_DIR := data/scan-results

# Default target
.PHONY: help
help:
	@echo "OSS LLM Lab - Available Targets"
	@echo ""
	@echo "Semgrep Scanning:"
	@echo "  make semgrep        - Run full semgrep scan on OWASP benchmark (~2,500 findings)"
	@echo "  make semgrep-test  - Quick test scan on first 10 files"
	@echo "  make semgrep-clean - Clean semgrep scan results"
	@echo ""
	@echo "FP Dataset Generation:"
	@echo "  make fp-dataset     - Generate representative FP dataset (150 findings)"
	@echo "  make fp-dataset-seeded SEED=12345 - Generate seeded FP dataset (reproducible)"
	@echo "  make fp-dataset-test - Quick test with small sample (10 findings)"
	@echo ""
	@echo "Build & Test:"
	@echo "  make build         - Build the lab CLI tool"
	@echo "  make test         - Run Go tests"
	@echo ""
	@echo "Example Workflows:"
	@echo ""
	@echo "1. Standard LLM Triage:"
	@echo "  make semgrep"
	@echo "  ./lab --scan-results data/scan-results/benchmark-full.json --pipeline single_prompt_v2 --model gpt-4o-mini --concurrency 5"
	@echo ""
	@echo "2. Test LLM on False Positives:"
	@echo "  make fp-dataset"
	@echo "  ./lab --scan-results data/testdata/false-positives-*.json --pipeline single_prompt_v3 --model gpt-4o-mini"

# Full benchmark semgrep scan
.PHONY: semgrep
semgrep:
	@echo "[+] Running semgrep on full OWASP benchmark..."
	@mkdir -p $(SCAN_RESULTS_DIR)
	@semgrep --json $(BENCHMARK_DIR) > $(SCAN_RESULTS_DIR)/benchmark-full.json
	@echo "[+] Scan complete: $(SCAN_RESULTS_DIR)/benchmark-full.json"
	@if command -v jq >/dev/null 2>&1; then \
		echo "[+] Findings: $$(jq '.results | length' $(SCAN_RESULTS_DIR)/benchmark-full.json)"; \
	else \
		echo "[+] Install 'jq' to see finding count"; \
	fi

# Quick test scan (first 10 files)
.PHONY: semgrep-test
semgrep-test:
	@echo "[+] Running quick test scan (first 10 files)..."
	@mkdir -p $(SCAN_RESULTS_DIR)
	@find $(BENCHMARK_DIR) -name "*.java" | head -10 | xargs semgrep --json > $(SCAN_RESULTS_DIR)/test-10.json
	@echo "[+] Test scan complete: $(SCAN_RESULTS_DIR)/test-10.json"
	@if command -v jq >/dev/null 2>&1; then \
		echo "[+] Findings: $$(jq '.results | length' $(SCAN_RESULTS_DIR)/test-10.json)"; \
	else \
		echo "[+] Install 'jq' to see finding count"; \
	fi

# Clean scan results
.PHONY: semgrep-clean
semgrep-clean:
	@echo "[+] Cleaning semgrep scan results..."
	@rm -f $(SCAN_RESULTS_DIR)/*.json
	@echo "[+] Scan results cleaned (gitkeep preserved)"

# Generate representative false positive dataset (150 findings)
.PHONY: fp-dataset
fp-dataset:
	@echo "[+] Generating representative FP dataset..."
	@go run cmd/build-fp-dataset/main.go --verbose
	@echo "[+] Done: Check data/testdata/ for output file"

# Generate FP dataset with custom seed (reproducible)
.PHONY: fp-dataset-seeded
fp-dataset-seeded:
	@if [ -z "$(SEED)" ]; then \
		echo "Error: SEED parameter required"; \
		echo "Usage: make fp-dataset-seeded SEED=12345"; \
		exit 1; \
	fi
	@echo "[+] Generating seeded FP dataset (seed=$(SEED))..."
	@go run cmd/build-fp-dataset/main.go --seed $(SEED) --verbose
	@echo "[+] Done: Check data/testdata/ for output file"

# Quick test with small sample (dev only)
.PHONY: fp-dataset-test
fp-dataset-test:
	@echo "[+] Generating small test dataset (10 findings)..."
	@echo "Note: This uses modified sample size for testing only"
	@go run cmd/build-fp-dataset/main.go --sample-size 10 --verbose
	@echo "[+] Done: Check data/testdata/ for output file"

# Build the lab CLI tool
.PHONY: build
build:
	@echo "[+] Building lab CLI..."
	@go build -o lab ./cmd/lab/
	@echo "[+] Built: ./lab"

# Run Go tests
.PHONY: test
test:
	@echo "[+] Running tests..."
	@go test ./internal/...

# Run a full experiment (semgrep + lab)
.PHONY: experiment
experiment: semgrep
	@echo "[+] Running LLM triage..."
	@./lab --scan-results $(SCAN_RESULTS_DIR)/benchmark-full.json --pipeline single_prompt_v2 --model gpt-4o-mini --concurrency 5
	@echo "[+] Experiment complete. Check experiments/ directory."

# Clean everything (data directories)
.PHONY: clean
clean:
	@echo "[+] Cleaning all generated data..."
	@rm -f $(SCAN_RESULTS_DIR)/*.json
	@rm -f data/testdata/*.json data/testdata/*.txt
	@rm -f data/cache/*
	@echo "[+] Data cleaned"
