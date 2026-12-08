package router

const (
	ContentTypeText = "text"
	ContntTypeImage = "image"
	RoleUser        = "user"
)

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Message struct {
	Role    string    `json:"role"`
	Content []Content `json:"content"`
}

type ChatRequest struct {
	Model             string    `json:"model"`
	Messages          []Message `json:"messages"`
	Temperature       int       `json:"temperature"`
	TopP              float64   `json:"top_p"`
	MaxTokens         int       `json:"max_tokens"`
	ReasoningEffort   string    `json:"reasoning_effort"`
	Seed              int       `json:"seed"`
	Stream            bool      `json:"stream"`
	ParallelToolCalls bool      `json:"parallel_tool_calls"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}
