package router

import "cli-agent/internal/tool"

func messages(bioRq, msgRq string, historyChat []tool.Content) []tool.Message {
	var output []tool.Message

	output = append(output, setMessage(bioRq))
	output = append(output, tool.Message{
		Role:    tool.RoleUser,
		Content: historyChat,
	})
	output = append(output, setMessage(msgRq))

	return output
}

func setMessage(text string) tool.Message {
	return tool.Message{
		Role: tool.RoleUser,
		Content: []tool.Content{
			{
				Type: tool.ContentTypeText,
				Text: text,
			},
		},
	}
}
