package analyzer

import (
	"context"
	"errors"

	"sast-llm-lab/internal/analyzer/common"
	"sast-llm-lab/internal/analyzer/pipelines"
)

type TriageEvaluator interface {
	Evaluate(ctx context.Context, req common.TriageRequest) (common.LLMResult, error)
}

func NewEvaluator(cfg common.AnalyzerConfig) (TriageEvaluator, error) {
	switch cfg.EngineType {
	case "single_prompt":
		return pipelines.NewSinglePrompt(cfg, "single_shot.tmpl")
	case "single_prompt_v2":
		return pipelines.NewSinglePrompt(cfg, "single_shot_v2.tmpl")
	case "single_prompt_v3":
		return pipelines.NewSinglePrompt(cfg, "single_shot_v3.tmpl")
	case "sgr":
		return pipelines.NewSGRPipeline(cfg)
	case "agent":
		return pipelines.NewAgentPipeline(cfg)
	default:
		return nil, errors.New("unknown evaluator engine: " + cfg.EngineType)
	}
}
