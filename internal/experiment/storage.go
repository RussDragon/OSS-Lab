package experiment

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"sast-llm-lab/internal/analyzer/common"
)

type ExperimentOutput struct {
	Experiment struct {
		ID        string `json:"id"`
		Directory string `json:"directory"`
		Timestamp string `json:"timestamp"`
		Config    struct {
			Pipeline    string `json:"pipeline"`
			Model       string `json:"model"`
			APIURL      string `json:"api_url"`
			Concurrency int    `json:"concurrency"`
		} `json:"config"`
	} `json:"experiment"`
	Results []Result `json:"results"`
	Summary struct {
		TotalCount int `json:"total_count"`
		TPCount    int `json:"tp_count"`
		FPCount    int `json:"fp_count"`
		NONECount  int `json:"none_count"`
	} `json:"summary"`
}

type Result struct {
	CheckID string               `json:"check_id"`
	Path    string               `json:"path"`
	Start   common.LineInfo      `json:"start"`
	End     common.LineInfo      `json:"end"`
	Extra   common.ExtraInfo     `json:"extra"`
	Status  common.FindingStatus `json:"status"`

	// V1/V2 fields
	LLMSolution   string `json:"llm_solution,omitempty"`
	LLMConfidence int    `json:"llm_confidence,omitempty"`

	// V3 fields
	Confidence       int                      `json:"confidence,omitempty"`
	AnalysisSteps    []string                 `json:"analysis_steps,omitempty"`
	FinalReasoning   string                   `json:"final_reasoning,omitempty"`
	SelfVerification *common.SelfVerification `json:"self_verification,omitempty"`

	RawResponse string `json:"raw_response"`
}

func SaveResults(expDir string, results interface{}) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	outputPath := filepath.Join(expDir, "results.json")
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	return nil
}
