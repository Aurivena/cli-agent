package router

import "cli-agent/internal/tool"

type ChatRequest struct {
	Model             string         `json:"model"`
	Messages          []tool.Message `json:"messages"`
	Temperature       float64        `json:"temperature"`
	TopP              float64        `json:"top_p"`
	MaxTokens         int            `json:"max_tokens"`
	ReasoningEffort   string         `json:"reasoning_effort"`
	Seed              int            `json:"seed"`
	Stream            bool           `json:"stream"`
	ParallelToolCalls bool           `json:"parallel_tool_calls"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}
