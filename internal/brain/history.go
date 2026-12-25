package brain

import (
	"cli-agent/internal/models"
	"sync"
)

type History struct {
	mu                      sync.Mutex
	context                 []models.Message
	MaxLenMessagesInHistory int
}

func NewHistory(maxLenMessagesInHistory int) *History {
	return &History{
		mu:                      sync.Mutex{},
		context:                 []models.Message{},
		MaxLenMessagesInHistory: maxLenMessagesInHistory,
	}
}

func (h *History) Append(user, assistant models.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.context = append(h.context, user, assistant)

	limit := h.MaxLenMessagesInHistory
	if limit <= 0 || len(h.context) <= limit {
		return
	}

	cut := len(h.context) - limit
	if cut%2 != 0 {
		cut++
	}
	h.context = h.context[cut:]
}

func (h *History) Get() []models.Message {
	h.mu.Lock()
	defer h.mu.Unlock()

	out := make([]models.Message, len(h.context))
	copy(out, h.context)
	return out
}
