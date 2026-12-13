package router

import (
	"bytes"
	"cli-agent/internal/brain/memory"
	"cli-agent/internal/tool"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Router struct {
	HistoryChat memory.History
	ApiKey      string
	Url         string
	Model       string
}

func NewRouter(maxLen int, apiKey, url, model string) *Router {
	return &Router{
		HistoryChat: *memory.NewMemory(maxLen),
		ApiKey:      apiKey,
		Url:         url,
		Model:       model}
}

func (r *Router) Ask(msg, msgType string) (string, error) {
	historyChat := r.HistoryChat.Get()

	msgReq := tool.Content{
		Type: tool.ContentTypeText,
		Text: msg,
	}

	rq := ChatRequest{
		Model: r.Model,
		Messages: []tool.Message{
			{
				Role:    tool.RoleUser,
				Content: historyChat,
			},
			{
				Role:    tool.RoleUser,
				Content: []tool.Content{msgReq},
			},
		},
		Temperature:       1,
		TopP:              0.8,
		MaxTokens:         2048,
		ReasoningEffort:   "none",
		Seed:              42,
		Stream:            false,
		ParallelToolCalls: true,
	}

	payload, err := json.Marshal(rq)
	if err != nil {
		return "", err
	}

	output, err := r.send(payload)
	if err != nil {
		return "", err
	}

	return output.Choices[0].Message.Content, nil
}

func (r *Router) send(payload []byte) (*ChatResponse, error) {
	var output ChatResponse

	req, err := http.NewRequest(http.MethodPost, r.Url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	setHeader(req, r.ApiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		errS := fmt.Sprintf("[ERROR] StatusCode %d", resp.StatusCode)
		return nil, errors.New(errS)
	}

	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&output); err != nil {
		return nil, err
	}

	if len(output.Choices) == 0 {
		return nil, errors.New("empty response")
	}

	return &output, nil
}

func setHeader(req *http.Request, apiKey string) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
}
