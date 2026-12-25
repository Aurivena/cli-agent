package router

import (
	"bufio"
	"cli-agent/internal/netR"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type ChatResponse struct {
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func (r *Router) requestStreamON(ctx context.Context, payload []byte) (string, error) {
	respBody, err := netR.RequestNewContext(ctx, r.client, payload, r.apiKey, r.ai.URL)
	if err != nil {
		return "", err
	}

	defer respBody.Close()

	var fullContent strings.Builder
	scanner := bufio.NewScanner(respBody)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if event, ok := strings.CutPrefix(line, "event:"); ok && strings.TrimSpace(event) == "error" {
			return "", errors.New("provider sent an SSE error event")
		}
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			if _, err := fmt.Fprintln(os.Stdout); err != nil {
				return "", err
			}
			return fullContent.String(), nil
		}
		var chunk ChatResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return "", err
		}
		if err := chunk.providerError(); err != nil {
			return "", err
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			if _, err := fmt.Fprint(os.Stdout, chunk.Choices[0].Delta.Content); err != nil {
				return "", err
			}
			fullContent.WriteString(chunk.Choices[0].Delta.Content)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("stream ended before [DONE]: %w", io.ErrUnexpectedEOF)
}

func (r *Router) requestStreamOFF(ctx context.Context, payload []byte) (string, error) {
	var output ChatResponse

	respBody, err := netR.RequestNewContext(ctx, r.client, payload, r.apiKey, r.ai.URL)
	if err != nil {
		return "", err
	}

	defer respBody.Close()

	if err := json.NewDecoder(respBody).Decode(&output); err != nil {
		return "", err
	}

	if err := output.providerError(); err != nil {
		return "", err
	}
	if len(output.Choices) == 0 {
		return "", errors.New("empty response")
	}

	return output.Choices[0].Message.Content, nil
}

func (response ChatResponse) providerError() error {
	if len(response.Error) == 0 || string(response.Error) == "null" {
		return nil
	}
	return fmt.Errorf("provider error: %s", response.Error)
}
