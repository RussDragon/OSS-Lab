package common

type AnalyzerConfig struct {
	APIURL          string
	APIKey          string
	ModelID         string
	PromptsPath     string
	EngineType      string
	ContextWindow   int    // Context window size in lines, or -1 for full file
	AgentPromptPath string // Path to agent system prompt markdown (for agent pipeline)
	AgentType       string // Opencode agent to use (e.g. "explore", "general")
}

func (c *AnalyzerConfig) GetContextWindow() int {
	if c.ContextWindow <= 0 {
		return 20 // default
	}
	return c.ContextWindow
}
