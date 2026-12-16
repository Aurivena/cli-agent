package brain

import (
	"strings"
	"sync"
)

type History struct {
	context       strings.Builder
	maxLenContext int
	mutex         sync.Mutex
}

func NewHistory(maxLenContext int) *History {
	return &History{
		context:       strings.Builder{},
		maxLenContext: maxLenContext,
		mutex:         sync.Mutex{},
	}
}

func (m *History) Append(message string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.context.WriteString(message)

	if m.context.Len() > m.maxLenContext {
		rest := m.context.String()[len(message):]
		m.context.Reset()
		m.context.WriteString(rest)
	}
}

func (m *History) Get() string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return strings.Clone(m.context.String())
}
