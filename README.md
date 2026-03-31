# OSS LLM Lab

Experimental CLI laboratory for researching LLM effectiveness in automatic triage of static analyzer results (semgrep) - classifying true-positive vs false-positive findings.

## Overview

This project researches how well LLMs can automatically classify security findings from semgrep:
- **True Positive (TP)** = Real vulnerability detected
- **False Positive (FP)** = Safe code incorrectly flagged

The goal is to reduce manual triage time by automating the classification of semgrep findings.

## Quick Start

```bash
# 1. Build the CLI tool
make build

# 2. Run semgrep scan on OWASP Benchmark
make semgrep

# 3. Run LLM triage analyzer
./lab \
  --scan-results data/scan-results/benchmark-full.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini \
  --concurrency 5

# 4. View results
ls experiments/
```

## False Positive Dataset Generation

Generate a representative sample of semgrep false positives for testing:

```bash
# Generate 150 representative false positives
make fp-dataset

# Test LLM on false positives (expected: most should be classified as FP)
./lab \
  --scan-results data/testdata/false-positives-*.json \
  --pipeline single_prompt_v3 \
  --model gpt-4o-mini
```

See `cmd/build-fp-dataset/README.md` for details.

## Prerequisites

- **Go 1.21+** - For building the CLI tool
- **Semgrep 1.154.0+** - For scanning code
- **LLM API Key** - Set `LLM_API_KEY` environment variable

## Installation

```bash
# Clone the repository
git clone https://github.com/your-org/oss-llm-lab.git
cd oss-llm-lab

# Build the CLI tool
make build

# Set your LLM API key
export LLM_API_KEY="your-openrouter-key"
```

## Directory Structure

```
OSS-LLM-Lab/
├── cmd/lab/           # Main CLI tool source code
├── internal/          # Core analyzer code
│   ├── analyzer/     # LLM evaluation pipelines
│   └── experiment/   # Experiment tracking
├── Makefile          # Build and scan targets
├── data/             # Input data (gitignored)
│   ├── repos/        # BenchmarkJava repository
│   └── scan-results/ # Semgrep scan outputs
└── experiments/      # Experiment results (committed to git)
```

## Available Pipelines

| Pipeline | Description |
|----------|-------------|
| `single_prompt` | Single prompt with ±20 line context (baseline) |
| `single_prompt_v2` | Enhanced prompt with structured analysis framework |
| `single_prompt_v3` | Latest version with improvements |
| `sgr` | Semgrep-specific pipeline |

### Pipeline Details

**single_prompt** - Basic zero-shot classification with code context

**single_prompt_v2** - Enhanced with:
- 4-step structured analysis (Data Flow, Sanitization, Control Flow, Function Safety)
- Concrete FP examples
- Safe function knowledge
- Better guidance for the LLM

**single_prompt_v3** - Latest improvements building on v2

**sgr** - Semgrep-specific pipeline optimized for semgrep rule output

## Makefile Targets

```bash
make help           # Show available targets
make semgrep       # Run full semgrep scan on OWASP Benchmark
make semgrep-test  # Quick test scan (first 10 files)
make semgrep-clean # Clean scan results
make build         # Build the lab CLI tool
make test          # Run Go tests
```

## Usage Examples

### Full Workflow

```bash
# Set up API key
export LLM_API_KEY="your-openrouter-key"

# Run semgrep scan
make semgrep

# Run LLM triage with specific configuration
./lab \
  --scan-results data/scan-results/benchmark-full.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini \
  --context-window 20 \
  --concurrency 5 \
  --experiment-id 2025-03-10-benchmark-v2
```

### Custom Context Window

```bash
# Test different context window sizes
./lab --scan-results data/scan-results/benchmark-full.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini \
  --context-window 100 \
  --experiment-id 2025-03-10-context-100
```

### Quick Test

```bash
# Test with 10 files before full run
make semgrep-test

# Run triage on test results
./lab \
  --scan-results data/scan-results/test-10.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini
```

## CLI Flags

```
--scan-results string    Path to semgrep results JSON (required)
--pipeline string       Pipeline: single_prompt, single_prompt_v2, single_prompt_v3, sgr (default: single_prompt)
--model string          LLM model ID (default: gpt-4o-mini)
--api-url string        OpenAI-compatible API URL (default: https://openrouter.ai/api/v1)
--api-key string        API Key (env var: LLM_API_KEY)
--concurrency int       Number of concurrent LLM workers (default: 5)
--context-window int    Context window size in lines: 20=default, 100=expanded, -1=full file (default: 20)
--experiment-id string  Experiment ID (auto-generated if not specified)
--experiments-dir string Experiments directory (default: experiments)
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `LLM_API_KEY` | API key for LLM service (required) |

### Supported LLM Providers

**OpenRouter** (recommended):
- `gpt-4o-mini` - Fast, cheap, good quality
- `gpt-4o` - Higher quality, more expensive
- `claude-3-haiku` - Cheap, fast

**OpenAI** (direct):
- `gpt-4o` - Highest quality
- `gpt-4o-turbo` - Faster than 4o

### Cost Estimation

| Model | Cost per 1K tokens | Estimated cost per finding |
|-------|-------------------|---------------------------|
| gpt-4o-mini | $0.00015 | ~$0.0005 |

**Example costs:**
- 100 findings: ~$0.05
- 1,000 findings: ~$0.50
- 2,500 findings: ~$1.25

## Experiment Results

Each experiment creates a directory:
```
experiments/2025-03-10-benchmark-v2/
├── config.json          # Experiment configuration
├── results.json        # Full LLM triage results
└── scan-results.json   # Semgrep findings
```

### Results Format

```json
{
  "experiment": {...},
  "results": [
    {
      "check_id": "java.lang.security.audit.sqli...",
      "path": "BenchmarkTest00001.java",
      "start": {"line": 42, "col": 13},
      "is_true_positive": true,
      "llm_solution": "Use PreparedStatement...",
      "llm_confidence": 85
    }
  ],
  "summary": {
    "total_count": 200,
    "tp_count": 80,
    "fp_count": 120,
    "none_count": 0
  }
}
```

## Research Findings

### Context Window Experiments (2025-03-09)

| Configuration | FP Detection Rate | Notes |
|--------------|-------------------|-------|
| v2 + 20 lines | 2.32% (6/259) | **Best** |
| v1 + 20 lines | 3.86% (10/259) | Baseline |
| v2 + 100 lines | 3.09% (8/259) | 33% worse |
| v1 + full file | 0.77% (2/259) | Worst |

### Key Insights

1. **More context ≠ better results**: 20 lines is optimal, more context degrades performance
2. **v2 prompt outperforms v1**: 40% improvement through structured analysis framework
3. **Still challenging**: Even best config only detects 2.32% of false positives correctly

### Recommendations

**For production use:**
```bash
./lab \
  --scan-results <semgrep-output.json> \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini \
  --context-window 20 \
  --concurrency 5
```

## Data Management

- `data/` directory is gitignored (contains large repositories and scan results)
- `experiments/` directory is committed to git (research foundation)
- Use `--experiment-id` to create specific experiment directories
- Each experiment is self-contained with config and results

## Development

### Running Tests

```bash
go test ./internal/...
```

### Adding New Pipelines

1. Create new pipeline in `internal/analyzer/pipelines/`
2. Add prompt template in `internal/analyzer/prompts/pipelines/`
3. Register in `internal/analyzer/interface.go`

### Code Structure

```
internal/
├── analyzer/
│   ├── common/           # Shared utilities (LLM client, context)
│   ├── pipelines/        # Evaluation strategies
│   │   ├── single_prompt.go
│   │   ├── sgr_pipeline.go
│   │   └── ...
│   └── prompts/          # Prompt templates (.tmpl files)
└── experiment/           # Experiment tracking
```

## License

[Add your license here]

## References

- [Semgrep](https://semgrep.dev/) - Static analysis tool
- [OWASP Benchmark](https://owasp.org/www-project-benchmark/) - Test suite for security tools
- [OpenRouter](https://openrouter.ai/) - LLM API aggregator
