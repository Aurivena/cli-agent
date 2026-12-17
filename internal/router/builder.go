package router

import "cli-agent/internal/tool"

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

func buildMessages(bio, msg string, memory []tool.Content, chat []tool.Message) []tool.Message {
	var output []tool.Message

	systemContent := append(memory, tool.Content{Type: tool.ContentTypeText, Text: bio})

	//system
	output = append(output, tool.Message{
		Role:    tool.RoleSystem,
		Content: systemContent,
	})

	//chat
	output = append(output, chat...)

	// msg
	output = append(output, tool.Message{
		Role: tool.RoleUser,
		Content: []tool.Content{
			{
				Type: tool.ContentTypeText,
				Text: msg,
			},
		},
	})

	return output
}
