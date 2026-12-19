package brain

import (
	"cli-agent/internal/models"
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

func (m *Memory) Get() []models.Content {
	m.mu.Lock()
	defer m.mu.Unlock()

	var output []models.Content
	for _, val := range m.sentences {
		output = append(output, models.Content{
			Type: models.ContentTypeText,
			Text: val,
		})
	}

	return output
}
