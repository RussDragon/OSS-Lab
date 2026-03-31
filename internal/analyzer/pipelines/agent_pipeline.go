package pipelines

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"sast-llm-lab/internal/analyzer/common"
)

type AgentPipeline struct {
	promptTemplate string
	model          string
	agentType      string
	maxTimeout     time.Duration
	workingDir     string
}

type agentVerdict struct {
	Status     string `json:"status"`
	Confidence int    `json:"confidence"`
	Reasoning  string `json:"reasoning"`
}

type opencodeEvent struct {
	Type      string          `json:"type"`
	Timestamp int64           `json:"timestamp"`
	Part      json.RawMessage `json:"part"`
}

type opencodeTextPart struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionID"`
	MessageID string `json:"messageID"`
	Type      string `json:"type"`
	Text      string `json:"text"`
}

type opencodeStepFinishPart struct {
	ID        string  `json:"id"`
	SessionID string  `json:"sessionID"`
	MessageID string  `json:"messageID"`
	Type      string  `json:"type"`
	Reason    string  `json:"reason"`
	Cost      float64 `json:"cost"`
	Tokens    struct {
		Total     int `json:"total"`
		Input     int `json:"input"`
		Output    int `json:"output"`
		Reasoning int `json:"reasoning"`
	} `json:"tokens"`
}

func NewAgentPipeline(cfg common.AnalyzerConfig) (*AgentPipeline, error) {
	if _, err := exec.LookPath("opencode"); err != nil {
		return nil, fmt.Errorf("opencode CLI not found in PATH. Install opencode or use a different pipeline")
	}

	promptPath := cfg.AgentPromptPath
	if promptPath == "" {
		promptPath = cfg.PromptsPath + "/agent_system.md"
	}

	data, err := os.ReadFile(promptPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load agent prompt from %s: %w", promptPath, err)
	}

	wd, _ := os.Getwd()

	return &AgentPipeline{
		promptTemplate: string(data),
		model:          cfg.ModelID,
		agentType:      cfg.AgentType,
		maxTimeout:     5 * time.Minute,
		workingDir:     wd,
	}, nil
}

func (p *AgentPipeline) Evaluate(ctx context.Context, req common.TriageRequest) (common.LLMResult, error) {
	userMsg := p.buildUserMessage(req)

	args := []string{"run", "--format", "json", "--dir", p.workingDir}
	if p.model != "" {
		args = append(args, "--model", p.model)
	}
	if p.agentType != "" {
		args = append(args, "--agent", p.agentType)
	}
	args = append(args, userMsg)

	timeoutCtx, cancel := context.WithTimeout(ctx, p.maxTimeout)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, "opencode", args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to start opencode: %w", err)
	}

	var textParts []string
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var event opencodeEvent
		if err := json.Unmarshal(line, &event); err != nil {
			continue
		}

		if event.Type == "text" {
			var textPart opencodeTextPart
			if err := json.Unmarshal(event.Part, &textPart); err == nil {
				textParts = append(textParts, textPart.Text)
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		if len(textParts) == 0 {
			return common.LLMResult{}, fmt.Errorf("opencode exited with error: %w\nstderr: %s", err, truncate(stderrBuf.String(), 1000))
		}
		common.Log.Warn("opencode exited with error but got partial output", "error", err, "stderr", truncate(stderrBuf.String(), 500))
	}

	fullText := strings.Join(textParts, "")

	if len(fullText) == 0 {
		return common.LLMResult{}, fmt.Errorf("empty response from opencode\nstderr: %s", truncate(stderrBuf.String(), 1000))
	}

	verdict, rawResponse, err := p.parseVerdict(fullText)
	if err != nil {
		return common.LLMResult{}, fmt.Errorf("failed to parse agent verdict: %w (raw: %s)", err, truncate(fullText, 500))
	}

	result := common.LLMResult{
		Status:         common.FindingStatus(verdict.Status),
		Confidence:     verdict.Confidence,
		FinalReasoning: verdict.Reasoning,
		RawResponse:    rawResponse,
	}

	return result, nil
}

func (p *AgentPipeline) buildUserMessage(req common.TriageRequest) string {
	var sb strings.Builder

	sb.WriteString(p.promptTemplate)
	sb.WriteString("\n\n## Finding to Analyze\n\n")
	sb.WriteString(fmt.Sprintf("- **Rule ID**: %s\n", req.Finding.CheckID))
	sb.WriteString(fmt.Sprintf("- **File**: %s\n", req.Finding.Path))
	sb.WriteString(fmt.Sprintf("- **Line**: %d\n", req.Finding.Start.Line))
	sb.WriteString(fmt.Sprintf("- **Severity**: %s\n", req.Finding.Extra.Severity))
	sb.WriteString(fmt.Sprintf("- **Message**: %s\n", req.Finding.Extra.Message))
	sb.WriteString("\nRead the source file and classify this finding. Return ONLY the JSON verdict.")

	return sb.String()
}

func (p *AgentPipeline) parseVerdict(fullText string) (*agentVerdict, string, error) {
	raw := fullText

	jsonStart := strings.Index(fullText, "{")
	jsonEnd := strings.LastIndex(fullText, "}")
	if jsonStart == -1 || jsonEnd == -1 || jsonEnd <= jsonStart {
		return nil, raw, fmt.Errorf("no JSON object found in response")
	}

	jsonStr := fullText[jsonStart : jsonEnd+1]

	var verdict agentVerdict
	if err := json.Unmarshal([]byte(jsonStr), &verdict); err != nil {
		return nil, raw, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if verdict.Status != "TP" && verdict.Status != "FP" && verdict.Status != "NONE" {
		return nil, raw, fmt.Errorf("invalid status: %s", verdict.Status)
	}

	if verdict.Confidence < 0 {
		verdict.Confidence = 0
	}
	if verdict.Confidence > 100 {
		verdict.Confidence = 100
	}

	return &verdict, raw, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
