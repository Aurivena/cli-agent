package router

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	errToManyRequest = errors.New("To many request")
)

func (r *Router) requestStreamON(ctx context.Context, payload []byte) (*ChatResponse, error) {
	var output ChatResponse
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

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

	var fullContent strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var chunk ChatResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			fmt.Print(chunk.Choices[0].Delta.Content)
			fullContent.WriteString(chunk.Choices[0].Delta.Content)
		}
	}
	fmt.Println()

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	output.Choices[0].Delta.Content = fullContent.String()

	return &output, nil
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
