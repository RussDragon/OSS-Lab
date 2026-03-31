# OSS LLM Lab - Technical Documentation

**Version**: 3.0.0  
**Status**: Simplified - Tools removed, Makefile-based workflow  
**Last Updated**: 2025-03-10

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Module: Analyzer](#module-analyzer)
4. [Module: Experiment](#module-experiment)
5. [Data Flow](#data-flow)
6. [Setup](#setup)
7. [Usage Examples](#usage-examples)
8. [CLI Reference](#cli-reference)
9. [Pipeline Details](#pipeline-details)
10. [Performance](#performance)

---

## Overview

### Purpose

**OSS LLM Lab** is an experimental CLI tool that uses Large Language Models (LLMs) to triage Static Application Security Testing (SAST) findings from **semgrep**. The goal is to reduce false positives by distinguishing between real vulnerabilities (True Positives) and safe code (False Positives).

### Problem Statement

Semgrep generates hundreds of findings, but many are false positives (safe code flagged as vulnerable). Manual triage is time-consuming and error-prone. LLMs can automate this process with high accuracy at low cost.

### Solution Architecture

```
┌─────────────┐
│   Semgrep  │  Scanner
│             │  make semgrep
└─────────────┘
       │
       ▼
    LLM Triage
    (./lab)    │
       │
       ▼
   Experiment
   Results
```

---

## Architecture

### High-Level Diagram

```
┌─────────────────┐
│    Makefile    │
│  (semgrep)     │
└─────────────┘
       │
       ▼
┌─────────────────┐
│   cmd/lab/     │  CLI
│    (main.go)   │
└─────────────┘
       │
       ▼
   Factory (interface.go)
   ┌───────────────────────┐
   │                    │
   │   SinglePrompt      │
   │   (pipelines/)     │
   │                    │
   │   SGR Pipeline     │
   │   (pipelines/)     │
   │                    │
   └───────────────────────┘
       │
       ▼
   Experiment Results
```

### Module Dependencies

```
cmd/lab/              → independent (CLI)
internal/analyzer/     → uses common/ context, LLM client, types
internal/experiment/   → independent
```

---

## Module: Analyzer

### Purpose

Evaluate semgrep findings using LLMs to classify them as True Positive (real vulnerability) or False Positive (safe code).

### Sub-Modules

#### `internal/analyzer/common/` - Shared Utilities

**Purpose**: Code shared by all analyzer implementations

##### Data Structures

```go
// TriageRequest - Input to evaluator
type TriageRequest struct {
    Finding       Finding  // Semgrep finding
    ContextWindow int     // Lines around finding to include
}

// LLMResult - Output from evaluator
type LLMResult struct {
    IsTP          bool   `json:"is_true_positive"`  // true = TP (red), false = FP (green)
    LLMSolution   string `json:"llm_solution"`      // Explanation or recommended fix
    LLMConfidence int    `json:"llm_confidence"`    // Confidence 0-100
    Status        FindingStatus                      // TP, FP, or NONE
    RawResponse   string `json:"raw_response"`      // Raw LLM response (debugging)
}
```

##### Context Extraction

```go
// ExtractWindow extracts window lines around centerLine from file
func ExtractWindow(filePath string, centerLine int, window int) (string, error)

// ExtractLinesExact extracts lines from startLine to endLine (inclusive)
func ExtractLinesExact(filePath string, startLine, endLine int) (string, error)
```

##### LLM Client

```go
type LLMClient struct {
    apiURL  string
    apiKey  string
    modelID string
}

func (c *LLMClient) Call(ctx context.Context, prompt string) (string, error)
```

**Features**:
- OpenAI-compatible API support
- JSON mode enforcement
- Bearer token authentication

**Supported APIs**:
- OpenRouter: `https://openrouter.ai/api/v1`
- OpenAI: `https://api.openai.com/v1`
- Any OpenAI-compatible endpoint

#### `internal/analyzer/interface.go` - Factory

```go
type TriageEvaluator interface {
    Evaluate(ctx context.Context, req TriageRequest) (LLMResult, error)
}

func NewEvaluator(cfg AnalyzerConfig) (TriageEvaluator, error)
```

**Supported Engines**:
- `single_prompt` - Basic single-shot classification
- `single_prompt_v2` - Enhanced with structured analysis
- `single_prompt_v3` - Latest improvements
- `sgr` - Semgrep-specific pipeline

#### Pipelines

##### single_prompt Pipeline

**Purpose**: Zero-shot evaluation with pre-extracted code context

**Flow**:
1. Extract context (±20 lines around finding)
2. Render prompt template
3. Call LLM API
4. Parse JSON response

**Prompt Template Variables**:
- `{{.CheckID}}` - Rule identifier
- `{{.Severity}}` - Finding severity
- `{{.Message}}` - Semgrep message
- `{{.FilePath}}` - File path
- `{{.Line}}` - Line number
- `{{.CodeContext}}` - Code around finding

**Performance**:
- 1 LLM call per finding
- ~3-5 seconds total
- Parallelizable via worker pool

##### single_prompt_v2 Pipeline

**Purpose**: Enhanced single-shot with structured analysis framework

**Improvements over v1**:
- 4-step analysis framework (Data Flow, Sanitization, Control Flow, Function Safety)
- Concrete FP examples in prompt
- Explicit safe function knowledge
- Better guidance for LLM reasoning

**Performance**:
- 1 LLM call per finding
- ~4-6 seconds total (longer prompt)
- 40% better FP detection than v1

##### SGR Pipeline

**Purpose**: Semgrep-specific pipeline that uses semgrep's native output format

**Features**:
- Parses semgrep's extra.metadata for rich context
- Uses specific vulnerability classifications
- Optimized for semgrep rule output

---

## Module: Experiment

### Purpose

Track and manage experiment runs with full reproducibility.

### Data Structures

```go
type Experiment struct {
    ID        ExperimentID
    Directory string
    Timestamp time.Time
    Config    Config
}

type Config struct {
    Pipeline     string
    Model        string
    APIURL       string
    APIKey       string
    Concurrency  int
    ContextWindow int
}
```

### Experiment Directory Structure

```
experiments/2025-03-10-benchmark-v2/
├── config.json          # Experiment configuration
├── results.json        # Full LLM triage results
├── scan-results.json   # Semgrep findings (optional)
└── summary.md         # Human-readable summary
```

---

## Data Flow

### Complete Flow

```
1. Generate Semgrep Scan
   make semgrep
       │
       ▼
   data/scan-results/benchmark-full.json

2. Run Analyzer
   ./lab --scan-results data/scan-results/benchmark-full.json
       │
       ▼
   experiments/YYYY-MM-DD-{experiment-id}/
   ├── config.json
   ├── results.json
   └── scan-results.json

3. View Results
   cat experiments/YYYY-MM-DD-{experiment-id}/results.json
```

### Step-by-Step Breakdown

#### 1. Semgrep Scan (Makefile)
```
User Input: make semgrep
          │
          ▼
    Execute: semgrep --json <benchmark-dir>
          │
          ▼
    Save: data/scan-results/benchmark-full.json
```

#### 2. Analyzer Execution
```
User Input: ./lab --scan-results <file.json>
          │
          ▼
    Load semgrep findings
          │
          ▼
    For each finding:
    ├─ Extract context (±20 lines)
    ├─ Render prompt
    ├─ Call LLM API
    └─ Parse response
          │
          ▼
    Save results to experiment directory
```

---

## Setup

### Prerequisites

1. **Go 1.21+**
   ```bash
   go version  # Should be 1.21 or higher
   ```

2. **Semgrep 1.154.0+**
   ```bash
   pip install semgrep
   semgrep --version
   ```

3. **LLM API Key**
   ```bash
   export LLM_API_KEY="your-openrouter-key"
   ```

### Installation

```bash
# Clone repository
git clone https://github.com/your-org/oss-llm-lab.git

# Build CLI
make build

# Verify
./lab --help
```

---

## Usage Examples

### Quick Test

```bash
# Test with 10 files
make semgrep-test

# Run triage
./lab --scan-results data/scan-results/test-10.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini
```

### Full Benchmark Run

```bash
# Set API key
export LLM_API_KEY="your-openrouter-key"

# Run semgrep
make semgrep

# Run full triage
./lab \
  --scan-results data/scan-results/benchmark-full.json \
  --pipeline single_prompt_v2 \
  --model gpt-4o-mini \
  --concurrency 5 \
  --experiment-id 2025-03-10-benchmark-v2
```

### Custom Context Window

```bash
# Test with 100-line context
./lab \
  --scan-results data/scan-results/benchmark-full.json \
  --pipeline single_prompt_v2 \
  --context-window 100 \
  --experiment-id 2025-03-10-context-100
```

---

## CLI Reference

### Main Command

```bash
./lab [flags]
```

### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--scan-results` | string | required | Path to semgrep results JSON |
| `--pipeline` | string | single_prompt | Pipeline: single_prompt, single_prompt_v2, single_prompt_v3, sgr |
| `--model` | string | gpt-4o-mini | LLM model ID |
| `--api-url` | string | https://openrouter.ai/api/v1 | OpenAI-compatible API URL |
| `--api-key` | string | env:LLM_API_KEY | API Key |
| `--concurrency` | int | 5 | Number of concurrent workers |
| `--context-window` | int | 20 | Lines around finding: 20, 100, -1 (full file) |
| `--experiment-id` | string | auto | Custom experiment ID |
| `--experiments-dir` | string | experiments | Experiments directory |

### Makefile Targets

| Target | Description |
|--------|-------------|
| `make help` | Show help |
| `make semgrep` | Full benchmark scan |
| `make semgrep-test` | Quick test (10 files) |
| `make semgrep-clean` | Clean scan results |
| `make build` | Build CLI tool |
| `make test` | Run Go tests |

---

## Pipeline Details

### single_prompt

**Prompt Structure**:
```
You are a security code analyst. Determine if a SAST finding is a True Positive or False Positive.

## Finding Details
- Rule ID: {check_id}
- Severity: {severity}
- Message: {message}
- File: {path}, Line: {line}

## Code Context
{context}

## Instructions
Return JSON with is_true_positive, llm_solution, llm_confidence
```

### single_prompt_v2

**Prompt Structure**:
```
You are a security code analyst. Analyze this SAST finding systematically.

## Finding Details
- Rule ID: {check_id}
- Severity: {severity}
- Message: {message}
- File: {path}, Line: {line}

## Code Context
{context}

## Analysis Framework
1. DATA FLOW: Trace user input from source to sink
2. SANITIZATION: Check for proper encoding/escaping
3. CONTROL FLOW: Analyze conditional logic
4. FUNCTION SAFETY: Check if called functions are safe

## False Positive Examples
[Examples of common FP patterns]

## Instructions
Return structured JSON analysis
```

### sgr

**Purpose**: Uses semgrep's native metadata for richer context

**Features**:
- Extracts CWE, OWASP references from semgrep
- Uses vulnerability classification
- Enhanced reasoning based on rule metadata

---

## Performance

### Benchmark Results

**Semgrep on OWASP Benchmark (2,766 Java files)**:
- **Findings**: ~2,400-2,500
- **Precision**: ~70%
- **Rules**: 118 Java rules + 47 multilang rules

### LLM Performance (gpt-4o-mini)

| Metric | Value |
|--------|-------|
| Cost per finding | ~$0.0005 |
| Processing time | ~3-5s per finding |
| Concurrent workers | 5 (recommended) |
| Full benchmark time | ~20-30 minutes |
| Full benchmark cost | ~$1.25 |

### Context Window Impact

| Context | FP Detection | Notes |
|---------|--------------|-------|
| 20 lines | 2.32% | Optimal |
| 100 lines | 3.09% | 33% worse |
| Full file | 0.77% | Worst |

**Insight**: More context ≠ better results. 20 lines is optimal.

---

## Version History

### v3.0.0 (2025-03-10)
- Removed all tools (semgrep-scan, generate-report, etc.)
- Added Makefile for semgrep scanning
- Simplified workflow
- Comprehensive README

### v2.0.0 (2025-03-09)
- Added v2, v3 prompt pipelines
- Added SGR pipeline
- Comprehensive experiments

### v1.0.0 (2025-03-09)
- Initial implementation
- single_prompt pipeline
- Basic workflow
