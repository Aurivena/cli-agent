package memory

import (
	"cli-agent/internal/tool"
	"sync"
)

type History struct {
	history []tool.Content
	maxLen  int
	mutex   sync.Mutex
}

func NewMemory(maxLen int) *History {
	return &History{
		history: []tool.Content{},
		maxLen:  maxLen,
		mutex:   sync.Mutex{},
	}
}

func (m *History) Append(message tool.Content) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if len(m.history) == m.maxLen {
		newHistory := []tool.Content{}
		for _, val := range m.history[1:] {
			newHistory = append(newHistory, val)
		}
		m.history = newHistory
	}

	m.history = append(m.history, message)
}

func (m *History) Get() []tool.Content {
	return m.history
}
