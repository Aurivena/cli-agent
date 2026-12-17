package router

import (
	"bytes"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/tool"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Router struct {
	historyChat *brain.History
	memory      *brain.Memory
	ai          bootstrap.AI
	apiKey      string
	client      *http.Client
}

func NewRouter(historyChat *brain.History, memory *brain.Memory, ai bootstrap.AI, apiKey string) *Router {
	return &Router{
		historyChat: historyChat,
		memory:      memory,
		ai:          ai,
		apiKey:      apiKey,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (r *Router) Ask(msg, bio string) (string, error) {
	rq := r.buildRequest()
	rq.Messages = buildMessages(bio, msg, r.memory.Get(), r.historyChat.Get())
	payload, err := json.Marshal(rq)
	if err != nil {
		return "", err
	}

	output, err := r.send(context.Background(), payload)
	if err != nil {
		return "", err
	}

	content := output.Choices[0].Message.Content

	r.historyAppend(content, msg)
	return content, nil
}

func (r *Router) historyAppend(assistantInput, userInput string) {
	assistantOutput := tool.Message{
		Role: tool.RoleAssistant,
		Content: []tool.Content{
			tool.Content{
				Type: tool.ContentTypeText,
				Text: assistantInput,
			},
		},
	}

	userOutput := tool.Message{
		Role: tool.RoleAssistant,
		Content: []tool.Content{
			tool.Content{
				Type: tool.ContentTypeText,
				Text: userInput,
			},
		},
	}

	r.historyChat.Append(assistantOutput, userOutput)
}

func (r *Router) send(ctx context.Context, payload []byte) (*ChatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var output ChatResponse

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.ai.URL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	setHeader(req, r.apiKey)

	resp, err := r.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("request exceeded timeout: %w", err)
		}
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("[ERROR] StatusCode %d: %s", resp.StatusCode, body)
	}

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
