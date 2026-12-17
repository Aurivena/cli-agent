package brain

import (
	"cli-agent/internal/tool"
	"sync"
)

type Memory struct {
	mu        sync.Mutex
	sentences []string
}

func NewMemory(sentences []string) *Memory {
	return &Memory{
		mu:        sync.Mutex{},
		sentences: sentences,
	}
}

func (m *Memory) Get() []tool.Content {
	m.mu.Lock()
	defer m.mu.Unlock()

	var output []tool.Content
	for _, val := range m.sentences {
		output = append(output, tool.Content{
			Type: tool.ContentTypeText,
			Text: val,
		})
	}

	return output
}
