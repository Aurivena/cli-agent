package brain

import (
	"slices"
	"sync"
)

type Memory struct {
	mutex     sync.Mutex
	sentences []string
}

func NewMemory(sentences []string) *Memory {
	return &Memory{
		sentences: sentences,
		mutex:     sync.Mutex{},
	}
}

func (m *Memory) Get() []string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return slices.Clone(m.sentences)
}
