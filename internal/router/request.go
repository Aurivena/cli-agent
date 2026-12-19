package router

import (
	"bufio"
	"cli-agent/internal/netR"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func (r *Router) requestStreamON(ctx context.Context, payload []byte) (*ChatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var output ChatResponse

	respBody, err := netR.RequestNewContext(ctx, r.client, payload, r.apiKey, r.ai.URL)
	if err != nil {
		return nil, err
	}

	defer respBody.Close()

	var fullContent strings.Builder
	scanner := bufio.NewScanner(respBody)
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

	output.Choices = []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	}{{Delta: struct {
		Content string `json:"content"`
	}{Content: fullContent.String()}}}

	return &output, nil
}

func (r *Router) requestStreamOFF(ctx context.Context, payload []byte) (*ChatResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var output ChatResponse

	respBody, err := netR.RequestNewContext(ctx, r.client, payload, r.apiKey, r.ai.URL)
	if err != nil {
		return nil, err
	}

	defer respBody.Close()

	if err := json.NewDecoder(respBody).Decode(&output); err != nil {
		return nil, err
	}

	if len(output.Choices) == 0 {
		return nil, errors.New("empty response")
	}

	return &output, nil
}
