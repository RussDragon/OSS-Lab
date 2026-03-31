package pipelines

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"text/template"

	"sast-llm-lab/internal/analyzer/common"
)

type SinglePromptPipeline struct {
	client *common.LLMClient
	tmpl   *template.Template
}

func NewSinglePrompt(cfg common.AnalyzerConfig, templateFile string) (*SinglePromptPipeline, error) {
	tmpl, err := template.ParseFiles(cfg.PromptsPath + "/pipelines/" + templateFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load prompt template: %w", err)
	}

	return &SinglePromptPipeline{
		client: common.NewLLMClient(cfg.APIURL, cfg.APIKey, cfg.ModelID),
		tmpl:   tmpl,
	}, nil
}

func (p *SinglePromptPipeline) Evaluate(ctx context.Context, req common.TriageRequest) (common.LLMResult, error) {
	var sourceContext string
	var err error

	windowSize := req.ContextWindow
	if windowSize == -1 {
		sourceContext, err = common.ExtractFullFile(req.Finding.Path)
	} else {
		sourceContext, err = common.ExtractWindow(req.Finding.Path, req.Finding.Start.Line, windowSize)
	}

	if err != nil {
		common.Log.Error("Failed to extract context", "file", req.Finding.Path, "line", req.Finding.Start.Line, "window", windowSize, "error", err)
		return common.LLMResult{}, fmt.Errorf("failed to extract context: %w", err)
	}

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

	rawResponse, err := p.client.Call(ctx, promptBuf.String())
	if err != nil {
		common.Log.Error("LLM call failed", "check_id", req.Finding.CheckID, "file", req.Finding.Path, "line", req.Finding.Start.Line, "error", err)
		return common.LLMResult{}, fmt.Errorf("LLM call failed: %w", err)
	}

	var result common.LLMResult
	if err := json.Unmarshal([]byte(rawResponse), &result); err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to parse LLM response: %w", err)
	}
	result.RawResponse = rawResponse

	return result, nil
}
