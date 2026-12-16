package router

import (
	"cli-agent/internal/tool"
)

func messages(memory []string, bioRq, msgRq, context string) []tool.Message {
	var output []tool.Message

	var memoryToolContent []tool.Content

	for _, val := range memory {
		tc := tool.Content{
			Type: tool.ContentTypeText,
			Text: val,
		}
		memoryToolContent = append(memoryToolContent, tc)
	}

	output = append(output, tool.Message{
		Role:    tool.RoleSystem,
		Content: memoryToolContent,
	})

	output = append(output, tool.Message{
		Role:    tool.RoleSystem,
		Content: setContent(bioRq),
	})

	output = append(output, tool.Message{
		Role:    tool.RoleAssistant,
		Content: setContent(context),
	})

	output = append(output, tool.Message{
		Role:    tool.RoleUser,
		Content: setContent(msgRq),
	})

	return output
}

func setContent(msg string) []tool.Content {
	return []tool.Content{
		{
			Type: tool.ContentTypeText,
			Text: msg,
		},
	}
}
