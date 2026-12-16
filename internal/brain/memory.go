package brain

import (
	"slices"
	"sync"
)

type Memory struct {
	mu                sync.Mutex
	sentences         []string
	MaxLenMemoryInput int
}

func NewMemory(maxLenMemoryInput int, sentences []string) *Memory {
	return &Memory{
		sentences:         sentences,
		MaxLenMemoryInput: maxLenMemoryInput,
	}
}

func (m *Memory) Get() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.sentences)
}
