package router

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func Ask(msg, msgType, model, url, apiKey string) (string, error) {
	var output ChatResponse

	rq := ChatRequest{
		Model: model,
		Messages: []Message{{
			Role:    RoleUser,
			Content: []Content{{Type: msgType, Text: msg}},
		}},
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

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	setHeader(req, apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		errS := fmt.Sprintf("[ERROR] StatusCode %d", resp.StatusCode)
		return "", errors.New(errS)
	}

	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&output); err != nil {
		return "", err
	}

	if len(output.Choices) == 0 {
		return "", errors.New("empty response")
	}
	return output.Choices[0].Message.Content, nil
}

func setHeader(req *http.Request, apiKey string) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
}
