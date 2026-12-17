package brain

import (
	"cli-agent/internal/tool"
	"sync"
)

type Memory struct {
	sentences []string
}

func NewMemory(sentences []string) *Memory {
	return &Memory{
		sentences: sentences,
	}
}

func (m *Memory) Get() []tool.Content {
	var output []tool.Content
	mu := sync.Mutex{}

	mu.Lock()
	defer mu.Unlock()

	for _, val := range m.sentences {
		output = append(output, tool.Content{
			Type: tool.ContentTypeText,
			Text: val,
		})
	}

	return output
}
