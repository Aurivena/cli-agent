package router

import (
	"bytes"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Router struct {
	HistoryChat brain.History
	Memory      brain.Memory
	ApiKey      string
	Url         string
	Model       string
	AI          bootstrap.AI
}

func NewRouter(cfg *bootstrap.Config, env *bootstrap.Env) *Router {
	return &Router{
		HistoryChat: *brain.NewHistory(cfg.ConfigYaml.Setting.MaxLenContext),
		Memory:      *brain.NewMemory(cfg.Sentences.Sentences),
		ApiKey:      env.ApiKey,
		Url:         env.URL,
		Model:       env.ModelAI,
		AI:          cfg.ConfigYaml.AI,
	}
}

func (r *Router) Ask(msg, msgType, bio string) (string, error) {
	rq := ChatRequest{
		Model:             r.Model,
		Messages:          messages(r.Memory.Get(), bio, msg, r.HistoryChat.Get()),
		Temperature:       r.AI.Temperature,
		TopP:              r.AI.TopP,
		MaxTokens:         r.AI.MaxTokens,
		ReasoningEffort:   r.AI.ReasoningEffort,
		Seed:              r.AI.Seed,
		Stream:            r.AI.Stream,
		ParallelToolCalls: r.AI.ParallelToolCalls,
	}

	payload, err := json.Marshal(rq)
	if err != nil {
		return "", err
	}

	output, err := r.send(payload)
	if err != nil {
		return "", err
	}

	content := output.Choices[0].Message.Content

	r.historyAppend(msg, content)

	return content, nil
}

func (r *Router) historyAppend(msgUser, content string) {
	merge := fmt.Sprintf("Запрос пользователя - %s\nПредыдущее сообщение - %s", msgUser, content)
	r.HistoryChat.Append(merge)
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
