package pipelines

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"text/template"

	"sast-llm-lab/internal/analyzer/common"
)

type SGRPipeline struct {
	client *common.LLMClient
	tmpl   *template.Template
}

func NewSGRPipeline(cfg common.AnalyzerConfig) (*SGRPipeline, error) {
	tmpl, err := template.ParseFiles(cfg.PromptsPath + "/pipelines/sgr_template.tmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to load SGR prompt template: %w", err)
	}
	return &SGRPipeline{
		client: common.NewLLMClient(cfg.APIURL, cfg.APIKey, cfg.ModelID),
		tmpl:   tmpl,
	}, nil
}

func (p *SGRPipeline) Evaluate(ctx context.Context, req common.TriageRequest) (common.LLMResult, error) {
	// 1. Extract context
	var sourceContext string
	var err error
	windowSize := req.ContextWindow
	if windowSize == -1 {
		sourceContext, err = common.ExtractFullFile(req.Finding.Path)
	} else {
		sourceContext, err = common.ExtractWindow(req.Finding.Path, req.Finding.Start.Line, windowSize)
	}
	if err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to extract context: %w", err)
	}

	// 2. Render prompt
	var promptBuf bytes.Buffer
	err = p.tmpl.Execute(&promptBuf, map[string]interface{}{
		"CheckID":     req.Finding.CheckID,
		"Severity":    req.Finding.Extra.Severity,
		"Message":     req.Finding.Extra.Message,
		"FilePath":    req.Finding.Path,
		"Line":        req.Finding.Start.Line,
		"CodeContext": sourceContext,
	})
	if err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to render prompt: %w", err)
	}

	// 3. Call LLM
	rawResponse, err := p.client.Call(ctx, promptBuf.String())
	if err != nil {
		return common.LLMResult{}, fmt.Errorf("LLM call failed: %w", err)
	}

	// 4. Parse SGR result
	var sgrResult common.SGResult
	if err := json.Unmarshal([]byte(rawResponse), &sgrResult); err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	// 5. Validate SGR result
	if err := common.ValidateSGRResult(sgrResult); err != nil {
		// Log validation error but don't fail - allow for debugging
		sgrResultJSON, _ := json.Marshal(sgrResult)
		common.Log.Error("SGR validation failed", "error", err, "result", string(sgrResultJSON))
	}

	// 6. Convert to LLMResult for compatibility
	result := common.LLMResult{
		Status:      common.FindingStatus(sgrResult.Verdict),
		Confidence:  sgrResult.Confidence,
		RawResponse: rawResponse,
	}

	// Serialize SGR evidence into FinalReasoning for backward compatibility
	sgrEvidenceJSON, _ := json.Marshal(map[string]interface{}{
		"verdict":         sgrResult.Verdict,
		"confidence":      sgrResult.Confidence,
		"data_source":     sgrResult.DataSource,
		"data_flow":       sgrResult.DataFlow,
		"control_flow":    sgrResult.ControlFlow,
		"safe_function":   sgrResult.SafeFunction,
		"sanitization":    sgrResult.Sanitization,
		"constant_eval":   sgrResult.ConstantEval,
		"final_reasoning": sgrResult.FinalReasoning,
	})
	result.FinalReasoning = string(sgrEvidenceJSON)

	return result, nil
}
