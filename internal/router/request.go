package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var (
	errToManyRequest = errors.New("To many request")
)

func (r *Router) requestStreamON(ctx context.Context, payload []byte) (*ChatResponse, error) {
	return nil, nil
}

func (r *Router) requestStreamOFF(ctx context.Context, payload []byte) (*ChatResponse, error) {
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
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, errToManyRequest
		}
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
