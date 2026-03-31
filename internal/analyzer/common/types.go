package common

import (
	"errors"
)

// FindingStatus represents the classification status of a finding
type FindingStatus string

const (
	FindingStatusTP   FindingStatus = "TP"   // True Positive - confirmed vulnerability
	FindingStatusFP   FindingStatus = "FP"   // False Positive - not a vulnerability
	FindingStatusNONE FindingStatus = "NONE" // Insufficient data to determine
)

// Finding represents a single semgrep finding
type Finding struct {
	CheckID string    `json:"check_id"`
	Path    string    `json:"path"`
	Start   LineInfo  `json:"start"`
	End     LineInfo  `json:"end"`
	Extra   ExtraInfo `json:"extra"`
}

// LineInfo represents a line and column number
type LineInfo struct {
	Line   int `json:"line"`
	Column int `json:"col"`
}

// ExtraInfo contains additional information about finding
type ExtraInfo struct {
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// SemgrepOutput represents complete semgrep JSON output
type SemgrepOutput struct {
	Results []Finding `json:"results"`
}

// TriageRequest is input to any evaluator
type TriageRequest struct {
	Finding       Finding
	ContextWindow int // Context window size from config
}

// LLMResult is structured output from any evaluator
type LLMResult struct {
	Status        FindingStatus `json:"status"`                   // "TP", "FP", or "NONE"
	LLMSolution   string        `json:"llm_solution,omitempty"`   // Explanation or recommended fix (v1/v2)
	LLMConfidence int           `json:"llm_confidence,omitempty"` // Confidence 0-100 (v1/v2)
	Confidence    int           `json:"confidence,omitempty"`     // Confidence 0-100 (v3)

	// V3-specific fields
	AnalysisSteps    []string          `json:"analysis_steps,omitempty"`
	FinalReasoning   string            `json:"final_reasoning,omitempty"`
	SelfVerification *SelfVerification `json:"self_verification,omitempty"`

	RawResponse string `json:"raw_response"` // Raw LLM response (for debugging)
}

// SelfVerification contains v3 self-check results
type SelfVerification struct {
	AmICertain                 bool `json:"am_i_certain"`
	CouldBeOtherInterpretation bool `json:"could_be_other_interpretation"`
	DidIMissControlFlow        bool `json:"did_i_miss_control_flow"`
}

// GetConfidence returns the confidence value from whichever field is populated
func (r *LLMResult) GetConfidence() int {
	if r.Confidence > 0 {
		return r.Confidence
	}
	return r.LLMConfidence
}

// GetSolution returns the solution text from whichever field is populated
func (r *LLMResult) GetSolution() string {
	if r.FinalReasoning != "" {
		return r.FinalReasoning
	}
	return r.LLMSolution
}

// EvaluatedFinding combines finding with LLM result
type EvaluatedFinding struct {
	Finding
	LLMResult
}

// APIResponse represents OpenAI-compatible API response envelope
type APIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// SGREvidence represents evidence with line numbers and reasoning
type SGREvidence struct {
	Lines     []int  `json:"lines"`     // Line numbers supporting this evidence
	Reasoning string `json:"reasoning"` // Explanation of this evidence
}

// DataSourceEvidence identifies user input source
type DataSourceEvidence struct {
	SGREvidence
	VariableName string `json:"variable_name"` // Exact variable name containing user input
}

// DataFlowEvidence traces data from source to sink
type DataFlowEvidence struct {
	SGREvidence
	SinkLines       []int  `json:"sink_lines,omitempty"` // Lines where sink is called
	PathDescription string `json:"path_description"`     // Flow path description
}

// SanitizationEvidence checks for encoding/sanitization
type SanitizationEvidence struct {
	SGREvidence
	SanitizerType string `json:"sanitizer_type,omitempty"` // Type: "HTML encoding", "SQL prepared statement", etc.
}

// ControlFlowEvidence analyzes conditions and reachability
type ControlFlowEvidence struct {
	SGREvidence
	EvaluationResult string `json:"evaluation_result"` // "always_true", "always_false", "conditional"
}

// SafeFunctionEvidence checks if dangerous function is actually safe
type SafeFunctionEvidence struct {
	SGREvidence
	IsSafe       bool   `json:"is_safe"`       // Whether function is safe
	FunctionName string `json:"function_name"` // Name of the function
}

// ConstantEvaluationEvidence evaluates math/constant expressions
type ConstantEvaluationEvidence struct {
	SGREvidence
	Expression string `json:"expression,omitempty"` // The constant expression
	Evaluation string `json:"evaluation,omitempty"` // Evaluation result (e.g., "208 > 200")
	Result     string `json:"result,omitempty"`     // "always true", "always false"
}

// SGResult is the complete schema-guided reasoning output
// Uses specific JSON objects instead of array of steps
type SGResult struct {
	Verdict    string `json:"verdict"`    // "TP", "FP", "NONE"
	Confidence int    `json:"confidence"` // 0-100

	// Evidence as specific objects (not array)
	DataSource     *SGDataSource     `json:"data_source,omitempty"`
	DataFlow       *SGDataFlow       `json:"data_flow,omitempty"`
	ControlFlow    *SGControlFlow    `json:"control_flow,omitempty"`
	SafeFunction   *SGSafeFunction   `json:"safe_function,omitempty"`
	Sanitization   *SGSanitization   `json:"sanitization,omitempty"`
	ConstantEval   *SGConstantEval   `json:"constant_eval,omitempty"`
	MissingContext *SGMissingContext `json:"missing_context,omitempty"`

	// Always required
	FinalReasoning string `json:"final_reasoning"` // Summary of reasoning
}

// Specific evidence object types
type SGDataSource struct {
	Lines        []int  `json:"lines"`
	VariableName string `json:"variable_name"`
	Reasoning    string `json:"reasoning"`
}

type SGDataFlow struct {
	Lines            []int  `json:"lines"`
	SourceProvenance string `json:"source_provenance"`
	SinkLines        []int  `json:"sink_lines"`
	PathDescription  string `json:"path_description"`
	Reasoning        string `json:"reasoning"`
}

type SGControlFlow struct {
	Lines      []int  `json:"lines"`
	Evaluation string `json:"evaluation"` // always_true, always_false, conditional
	Reasoning  string `json:"reasoning"`
}

type SGSafeFunction struct {
	Lines        []int  `json:"lines"`
	IsSafe       bool   `json:"is_safe"`
	FunctionName string `json:"function_name"`
	Reasoning    string `json:"reasoning"`
}

type SGSanitization struct {
	Lines         []int  `json:"lines"`
	SanitizerType string `json:"sanitizer_type"`
	Reasoning     string `json:"reasoning"`
}

type SGConstantEval struct {
	Lines      []int  `json:"lines"`
	Expression string `json:"expression"`
	Evaluation string `json:"evaluation"`
	Result     string `json:"result"` // always_true, always_false
	Reasoning  string `json:"reasoning"`
}

type SGMissingContext struct {
	MissingComponent string `json:"missing_component"`
	Reasoning        string `json:"reasoning"`
}

// ValidateSGRResult validates that SGR result meets requirements
func ValidateSGRResult(result SGResult) error {
	// 1. Verdict is required
	if result.Verdict == "" {
		return errors.New("verdict is required")
	}
	if result.Verdict != "TP" && result.Verdict != "FP" && result.Verdict != "NONE" {
		return errors.New("verdict must be TP, FP, or NONE")
	}

	// 2. Confidence is required and valid
	if result.Confidence < 0 || result.Confidence > 100 {
		return errors.New("confidence must be 0-100")
	}

	// 3. Final reasoning is required
	if result.FinalReasoning == "" {
		return errors.New("final_reasoning is required")
	}

	// 4. At least one evidence object must be populated
	hasEvidence := result.DataSource != nil ||
		result.DataFlow != nil ||
		result.ControlFlow != nil ||
		result.SafeFunction != nil ||
		result.Sanitization != nil ||
		result.ConstantEval != nil ||
		result.MissingContext != nil

	if !hasEvidence {
		return errors.New("at least one evidence object is required")
	}

	// 5. For TP: require data_flow evidence
	if result.Verdict == "TP" {
		if result.DataFlow == nil {
			return errors.New("TP verdict requires data_flow evidence")
		}

		// КРИТИЧЕСКИЙ БЛОК: Защита от галлюцинаций источника
		prov := result.DataFlow.SourceProvenance
		if prov == "external_argument" || prov == "unknown" {
			// Если источник вне файла, мы не можем утверждать, что это TP.
			// Модель попыталась схитрить. Валидатор отклоняет это.
			return errors.New("TP verdict is invalid when source_provenance is external_argument or unknown. Must be NONE")
		}
	}

	// 7. For FP: require at least one FP evidence type
	if result.Verdict == "NONE" {
		if result.MissingContext == nil {
			return errors.New("NONE verdict requires missing_context object to explain what is lacking")
		}
	}

	// 7. For FP: require at least one FP evidence type
	if result.Verdict == "FP" {
		hasFPEvidence := result.SafeFunction != nil ||
			result.ControlFlow != nil ||
			result.ConstantEval != nil ||
			result.Sanitization != nil
		if !hasFPEvidence {
			return errors.New("FP verdict requires at least one FP evidence (safe_function, control_flow, constant_eval, sanitization)")
		}
	}

	return nil
}
