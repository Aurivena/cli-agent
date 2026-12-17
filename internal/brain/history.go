package brain

import (
	"cli-agent/internal/tool"
	"slices"
	"sync"
)

type History struct {
	context       []tool.Message
	maxLenContext int
}

func NewHistory(maxLenContext int) *History {
	return &History{
		context:       []tool.Message{},
		maxLenContext: maxLenContext,
	}
}

func (h *History) Append(assistant, user tool.Message) {
	mu := sync.Mutex{}
	mu.Lock()
	defer mu.Unlock()

	h.context = append(h.context, assistant)
	h.context = append(h.context, user)
}

func (h *History) Get() []tool.Message {
	mu := sync.Mutex{}
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(h.context)
}
