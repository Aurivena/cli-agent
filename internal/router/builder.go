package router

import (
	"cli-agent/internal/models"
)

type ChatRequest struct {
	Model             string           `json:"model"`
	Messages          []models.Message `json:"messages"`
	Temperature       float64          `json:"temperature"`
	TopP              float64          `json:"top_p"`
	MaxTokens         int              `json:"max_tokens"`
	ReasoningEffort   string           `json:"reasoning_effort"`
	Seed              int              `json:"seed"`
	Stream            bool             `json:"stream"`
	ParallelToolCalls bool             `json:"parallel_tool_calls"`
}

func (r *Router) buildRequest() ChatRequest {
	return ChatRequest{
		Model:             r.ai.ModelAI,
		Messages:          nil,
		Temperature:       r.ai.Temperature,
		TopP:              r.ai.TopP,
		MaxTokens:         r.ai.MaxTokens,
		ReasoningEffort:   r.ai.ReasoningEffort,
		Seed:              r.ai.Seed,
		Stream:            r.ai.Stream,
		ParallelToolCalls: r.ai.ParallelToolCalls,
	}
}

func buildMessages(bio, msg string, memory []models.Content, chat []models.Message) []models.Message {
	var output []models.Message

	systemContent := append(memory, models.Content{Type: models.ContentTypeText, Text: bio})

	//system
	output = append(output, models.Message{
		Role:    models.RoleSystem,
		Content: systemContent,
	})

	//chat
	output = append(output, chat...)

	// msg
	output = append(output, models.Message{
		Role: models.RoleUser,
		Content: []models.Content{
			{
				Type: models.ContentTypeText,
				Text: msg,
			},
		},
	})

	return output
}
